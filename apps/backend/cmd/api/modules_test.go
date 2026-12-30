package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var protoPackage = regexp.MustCompile(`/generated/proto/([a-z]+)/v1(?:/|$)`)

// The tests only read the graph. Parse the tree once per test binary.
func moduleEdges(t *testing.T) map[string][]string {
	t.Helper()
	edges, err := readModuleEdges()
	require.NoError(t, err)
	return edges
}

// A module depends on another when its code speaks the other's proto package: it calls it or hears its events. The
// deprecated mint's package is auth's.
var readModuleEdges = sync.OnceValues(func() (map[string][]string, error) {
	owners := map[string]string{"session": "auth"}
	modules, err := os.ReadDir("../../internal")
	if err != nil {
		return nil, fmt.Errorf("list modules: %w", err)
	}

	edges := map[string][]string{}
	for _, module := range modules {
		if !module.IsDir() || module.Name() == "shared" {
			continue
		}
		name := module.Name()
		edges[name] = nil
		err := filepath.WalkDir(filepath.Join("../../internal", name), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err //nolint:wrapcheck // the test reads it.
			}
			for _, imported := range file.Imports {
				importPath := strings.Trim(imported.Path.Value, `"`)
				if name == "arbitration" || name == "planet" || name == "void" {
					if local, ok := strings.CutPrefix(importPath, "github.com/raphoester/clickplanet.lol-backend/internal/"); ok {
						owner, _, _ := strings.Cut(local, "/")
						if owner != "shared" && owner != name {
							return fmt.Errorf("%s imports %s outside %s", path, owner, name)
						}
					}
				}
				match := protoPackage.FindStringSubmatch(importPath)
				if match == nil {
					continue
				}
				owner := match[1]
				if alias, ok := owners[owner]; ok {
					owner = alias
				}
				if owner != name && !slices.Contains(edges[name], owner) {
					edges[name] = append(edges[name], owner)
				}
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("read imports of %s: %w", name, err)
		}
	}
	return edges, nil
})

func TestTheModulesDependOnEachOtherWithNoCycle(t *testing.T) {
	edges := moduleEdges(t)

	const (
		unseen = iota
		open
		done
	)
	state := map[string]int{}
	var path []string
	var visit func(module string)
	visit = func(module string) {
		switch state[module] {
		case open:
			assert.Fail(t, "a cycle between modules", "%s -> %s", strings.Join(path, " -> "), module)
			return
		case done:
			return
		}
		state[module] = open
		path = append(path, module)
		for _, next := range edges[module] {
			visit(next)
		}
		path = path[:len(path)-1]
		state[module] = done
	}
	for module := range edges {
		visit(module)
	}
}

// Progression calls the bonuses module with what each account unlocked, in the bonuses' words: the gamemaster plays
// the bonuses' rule sets and progression hears the gamemaster, so progression is downstream of the bonuses.
func TestProgressionTellsTheBonusesWhatEachAccountUnlocked(t *testing.T) {
	edges := moduleEdges(t)

	assert.Contains(t, edges["progression"], "bonuses")
	assert.NotContains(t, edges["bonuses"], "progression", "the bonuses module knows no level")
}

func TestOnlyPlayerAlertsAndTheConnectorSpeakAuthsLanguage(t *testing.T) {
	var speakers []string
	for module, upstream := range moduleEdges(t) {
		if slices.Contains(upstream, "auth") {
			speakers = append(speakers, module)
		}
	}
	slices.Sort(speakers)

	assert.Equal(t, []string{"alerts", "mcp", "player"}, speakers)
}

func TestProgressionKnowsPlayerAndNotAuth(t *testing.T) {
	upstream := moduleEdges(t)["progression"]

	assert.Contains(t, upstream, "player")
	assert.NotContains(t, upstream, "auth", "auth is player's detail; progression verifies tokens with the verifier cpbootstrap hands it")
}

// The bonuses module is downstream of planet, as missions is: it pays through planet's wallet, hears player's new
// players, and pays the boxes the boxes tell caught and the right answers the quizzes tell. Planet never names it.
func TestTheBonusesSpeakPlanetsPlayersTheBoxesAndTheQuizzesLanguageAlone(t *testing.T) {
	edges := moduleEdges(t)

	assert.ElementsMatch(t, []string{"planet", "player", "boxes", "quizzes"}, edges["bonuses"])
	assert.NotContains(t, edges["planet"], "bonuses", "planet knows nothing of the bonuses module")
}

// The boxes hear planet's clicks and read its room and its freeze. They tell a box caught and pay nothing: no module
// they speak to hears them back.
func TestTheBoxesSpeakPlanetsLanguageAlone(t *testing.T) {
	edges := moduleEdges(t)

	assert.ElementsMatch(t, []string{"planet"}, edges["boxes"])
	assert.NotContains(t, edges["planet"], "boxes", "planet knows nothing of the boxes")
}

// The quizzes hear planet's clicks, read its board and its freeze, and hear player's forgotten accounts. They tell an
// answer and pay nothing: no module they speak to hears them back.
func TestTheQuizzesSpeakPlanetsAndPlayersLanguageAlone(t *testing.T) {
	edges := moduleEdges(t)

	assert.ElementsMatch(t, []string{"planet", "player"}, edges["quizzes"])
	assert.NotContains(t, edges["planet"], "quizzes", "planet knows nothing of the quizzes")
	assert.NotContains(t, edges["player"], "quizzes", "player knows nothing of the quizzes")
}

func TestTheModulesThatPlayOrReadTheBonusesRulesSpeakItsLanguage(t *testing.T) {
	edges := moduleEdges(t)

	for _, module := range []string{"gamemaster", "promo"} {
		assert.Contains(t, edges[module], "bonuses", module)
	}
}

func TestTheModulesThatPlayHearOrReadTheBoxesSpeakTheirLanguage(t *testing.T) {
	edges := moduleEdges(t)

	for _, module := range []string{"gamemaster", "promo", "antibot", "missions", "progression", "bonuses"} {
		assert.Contains(t, edges[module], "boxes", module)
	}
}

func TestTheModulesThatPlayHearOrReadTheQuizzesSpeakTheirLanguage(t *testing.T) {
	edges := moduleEdges(t)

	for _, module := range []string{"gamemaster", "promo", "missions", "progression", "bonuses"} {
		assert.Contains(t, edges[module], "quizzes", module)
	}
}

func TestShopHearsFlagsAndCallsFlagsProgressionAndChatAndOnlyPromoAsksShop(t *testing.T) {
	edges := moduleEdges(t)

	assert.ElementsMatch(t, []string{"flags", "progression", "chat"}, edges["shop"])
	assert.NotContains(t, edges["flags"], "shop", "flags publishes removals and withdrawn approvals without calling the wallet")
	for module, upstream := range edges {
		if module == "promo" {
			assert.Contains(t, upstream, "shop", module)
			continue
		}
		assert.NotContains(t, upstream, "shop", module)
	}
}

func TestFlagsDependOnlyOnArbitration(t *testing.T) {
	edges := moduleEdges(t)

	assert.Equal(t, []string{"arbitration"}, edges["flags"])
	var speakers []string
	for module, upstream := range edges {
		if slices.Contains(upstream, "flags") {
			speakers = append(speakers, module)
		}
	}
	assert.ElementsMatch(t, []string{"alerts", "coins", "planet", "promo", "shop"}, speakers)
}

// Promo sends every marketing mail, so nothing may depend on it: it hears player's departures and asks player an
// account's address, language and departure, flags the flags that wait, the shop its sale, and the others what a
// teaser shows. No module hears or asks promo.
func TestPromoHearsPlayerAndNoModuleSpeaksPromosLanguage(t *testing.T) {
	edges := moduleEdges(t)

	assert.ElementsMatch(t, []string{
		"planet", "bonuses", "boxes", "quizzes", "gamemaster", "scoring", "publishing", "player", "flags", "shop",
	}, edges["promo"])
	for module, upstream := range edges {
		assert.NotContains(t, upstream, "promo", module)
	}
}

// The chat knows no game: the announcements module hears the game's facts and asks the chat, in the chat's words, to
// show each line. So the chat speaks no gamemaster, missions, flag missions or scoring, and no module speaks the
// announcements'.
func TestTheChatSpeaksNoGameAndNoModuleSpeaksTheAnnouncements(t *testing.T) {
	edges := moduleEdges(t)

	assert.ElementsMatch(t, []string{"arbitration", "planet", "player", "support"}, edges["chat"])
	for _, game := range []string{"gamemaster", "missions", "flagmissions", "scoring"} {
		assert.NotContains(t, edges["chat"], game, "the chat speaks %s's language", game)
	}
	assert.ElementsMatch(t, []string{"chat", "gamemaster", "flagmissions", "clashes", "planet", "player", "scoring"},
		edges["announcements"])
	for module, upstream := range edges {
		assert.NotContains(t, upstream, "announcements", module)
	}
}

func TestArbitrationIsUpstreamOfItsCallersAndListeners(t *testing.T) {
	edges := moduleEdges(t)

	assert.Empty(t, edges["arbitration"])
	var speakers []string
	for module, upstream := range edges {
		if slices.Contains(upstream, "arbitration") {
			speakers = append(speakers, module)
		}
	}
	assert.ElementsMatch(t, []string{"chat", "flags", "antibot"}, speakers)
}

func TestTheClipsSpeakPlanetsPlayersAndPublishingsLanguageAlone(t *testing.T) {
	edges := moduleEdges(t)

	assert.ElementsMatch(t, []string{"planet", "player", "publishing"}, edges["clips"])
	for module, upstream := range edges {
		assert.NotContains(t, upstream, "clips", module)
	}
}

// The flag missions hear the gamemaster's days and planet's takes and strikes, ask planet the map and scoring the
// season's table, and grant points in scoring's words. They never hear a player's missions: the two change for
// different reasons. The announcements alone hear them, each mission done.
func TestTheFlagMissionsSpeakTheGamemastersPlanetsAndScoringsLanguageAlone(t *testing.T) {
	edges := moduleEdges(t)

	assert.ElementsMatch(t, []string{"gamemaster", "planet", "scoring"}, edges["flagmissions"])
	for module, upstream := range edges {
		if module == "announcements" {
			assert.Contains(t, upstream, "flagmissions", module)
			continue
		}
		assert.NotContains(t, upstream, "flagmissions", module)
	}
	assert.NotContains(t, edges["missions"], "scoring", "a player's missions grant no season points")
}

// A player's missions come one after another, with no day since 2026-12-02: they hear planet's, the boxes' and the
// quizzes' facts and player's accounts, and speak no gamemaster and no scoring. The gamemaster plays their rule sets
// by name, so it is downstream of them, and so is a module that pays for a mission done and keeps sets the gamemaster
// plays.
func TestTheMissionsSpeakNoGamemasterAndTheGamemasterPlaysTheirSets(t *testing.T) {
	edges := moduleEdges(t)

	assert.ElementsMatch(t, []string{"boxes", "planet", "player", "quizzes"}, edges["missions"])
	assert.NotContains(t, edges["missions"], "gamemaster", "a player's missions know no day")
	assert.NotContains(t, edges["missions"], "scoring", "a player's missions grant no season points")
	assert.Contains(t, edges["gamemaster"], "missions", "the gamemaster plays the missions' rule sets")
}

// The coins hear the missions done and the players forgotten, ask the bonuses what a buyer unlocked and progression the
// days an account played, and hand what they sell to the module that keeps it: charges to planet's wallet, streak
// freezes to progression, flag time to the flags module's credits. Their rates and offers are one document, not sets
// the gamemaster plays: progression hears the gamemaster, so gamemaster → coins → progression → gamemaster would be a
// cycle. No module hears or asks the coins.
func TestTheCoinsSpeakMissionsPlayersPlanetsTheBonusesProgressionsAndTheFlagsLanguageAloneAndNoModuleSpeaksTheirs(t *testing.T) {
	edges := moduleEdges(t)

	assert.ElementsMatch(t, []string{"bonuses", "flags", "missions", "planet", "player", "progression"}, edges["coins"])
	assert.NotContains(t, edges["gamemaster"], "coins", "the gamemaster plays no coin rules")
	for module, upstream := range edges {
		assert.NotContains(t, upstream, "coins", module)
	}
}

// The organism can ask Planet to change an occupation. Planet never calls it.
func TestVoidUsesOnlyPlanet(t *testing.T) {
	edges := moduleEdges(t)
	assert.ElementsMatch(t, []string{"planet"}, edges["void"])
	assert.NotContains(t, edges["planet"], "void")
}
