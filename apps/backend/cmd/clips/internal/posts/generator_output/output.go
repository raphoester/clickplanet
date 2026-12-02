package generator_output

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
	clipsv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/clips/v1"
)

const (
	clipSuffix  = ".json"
	videoSuffix = ".mp4"
)

var decoder = protojson.UnmarshalOptions{DiscardUnknown: true}

type FindingsFile string

func (f FindingsFile) Findings(_ context.Context) (posts.Findings, error) {
	raw, err := os.ReadFile(string(f)) //nolint:gosec // the file the operator of the job named.
	if err != nil {
		return posts.Findings{}, fmt.Errorf("failed to read the findings: %w", err)
	}

	var written clipsv1.Findings
	if err := decoder.Unmarshal(raw, &written); err != nil {
		return posts.Findings{}, fmt.Errorf("the findings %s are not a clips.v1.Findings: %w", string(f), err)
	}

	findings := posts.Findings{
		Since: written.GetSince().AsTime(), Until: written.GetUntil().AsTime(),
		Names: written.GetNames(), Continents: map[string]string{}, ContinentTiles: map[string]int{}, Anthems: written.GetAnthems(),
		Day: int(written.GetDay()),
	}
	for _, continent := range written.GetContinents() {
		findings.Continents[continent.GetName()] = continent.GetFlag()
		findings.ContinentTiles[continent.GetName()] = int(continent.GetTiles())
	}
	for _, front := range written.GetFronts() {
		findings.Fronts = append(findings.Fronts, frontOf(front))
	}
	for _, tour := range written.GetTours() {
		findings.Tours = append(findings.Tours, posts.Tour{
			Flag: tour.GetFlag(), Since: tour.GetSince().AsTime(), Until: tour.GetUntil().AsTime(), Took: int(tour.GetTook()),
			ByContinent: countsOf(tour.GetByContinent()), TookFrom: countsOf(tour.GetTookFrom()), NextTook: int(tour.GetNextTook()),
			Solidity: tour.GetSolidity(), Bombs: int(tour.GetBombs()),
			FlippedByContinent: countsOf(tour.GetFlippedByContinent()), Fighters: fightersOf(tour.GetFighters()),
			Players: int(tour.GetPlayers()),
		})
	}
	for _, place := range written.GetPlaces() {
		findings.Places = append(findings.Places, posts.Place{
			Kind: posts.PlaceKind(place.GetKind()), Code: place.GetCode(), Continent: place.GetContinent(), Tiles: int(place.GetTiles()),
			Holder: place.GetHolder(), Held: int(place.GetHeld()), Share: place.GetShare(), Rivals: countsOf(place.GetRivals()),
			Changed: int(place.GetChanged()), FlippedByContinent: countsOf(place.GetFlippedByContinent()),
			Fighters: fightersOf(place.GetFighters()), Players: int(place.GetPlayers()),
		})
	}
	for _, saga := range written.GetSagas() {
		findings.Sagas = append(findings.Sagas, sagaOf(saga))
	}
	for _, path := range written.GetPaths() {
		findings.Paths = append(findings.Paths, pathOf(path))
	}
	findings.Lists = listsOf(written.GetLists())
	for _, seasonal := range written.GetSeasonal() {
		facts, err := factsOf(seasonal.GetFacts())
		if err != nil {
			return posts.Findings{}, err
		}
		findings.Seasonal = append(findings.Seasonal, posts.Seasonal{
			Title: seasonal.GetTitle(), Key: keyOf(seasonal.GetKey()), Countries: seasonal.GetCountries(), Teasers: seasonal.GetTeasers(),
			Facts: facts,
		})
	}
	return posts.FindingsOf(findings) //nolint:wrapcheck // a pure delegation: the domain already named what is wrong.
}

func frontOf(written *clipsv1.Front) posts.Front {
	front := posts.Front{
		Scope: written.GetScope(), Since: written.GetSince().AsTime(), Until: written.GetUntil().AsTime(),
		TilesChanged: int(written.GetTilesChanged()), Captured: int(written.GetCaptured()),
		Bombs: int(written.GetBombs()), Spreads: int(written.GetSpreads()), Enclosures: int(written.GetEnclosures()), Score: written.GetScore(),
	}
	for _, country := range written.GetCountries() {
		front.Countries = append(front.Countries, posts.FrontCountry{
			Code: country.GetCode(), Continent: country.GetContinent(), Tiles: int(country.GetTiles()), Changed: int(country.GetChanged()),
			HoldersStart: countsOf(country.GetHoldersStart()), HoldersEnd: countsOf(country.GetHoldersEnd()), Takers: countsOf(country.GetTakers()),
		})
	}
	for _, flag := range written.GetFlags() {
		front.Flags = append(front.Flags, posts.FrontFlag{
			Code: flag.GetCode(), Continent: flag.GetContinent(), Took: int(flag.GetTook()), Filled: int(flag.GetFilled()), Lost: int(flag.GetLost()),
			TookFrom: countsOf(flag.GetTookFrom()), Solidity: flag.GetSolidity(), FlippedByContinent: countsOf(flag.GetFlippedByContinent()),
			Fighters: fightersOf(flag.GetFighters()), Players: int(flag.GetPlayers()),
		})
	}
	for _, phase := range written.GetPhases() {
		front.Phases = append(front.Phases, posts.FrontPhase{
			Since: phase.GetSince().AsTime(), Until: phase.GetUntil().AsTime(), Leader: phase.GetLeader(), Took: int(phase.GetTook()),
			TookFrom: countsOf(phase.GetTookFrom()), Countries: countsOf(phase.GetCountries()), Lost: int(phase.GetLost()),
			OthersTook: countsOf(phase.GetOthersTook()),
		})
	}
	return front
}

func sagaOf(written *clipsv1.Saga) posts.Saga {
	saga := posts.Saga{
		Kind: posts.PlaceKind(written.GetKind()), Code: written.GetCode(), Continent: written.GetContinent(), Tiles: int(written.GetTiles()),
		Holder: written.GetHolder(), Share: written.GetShare(), Since: timeOf(written.GetSince()), Until: timeOf(written.GetUntil()),
	}
	for _, reign := range written.GetReigns() {
		saga.Reigns = append(saga.Reigns, posts.Reign{
			Flag: reign.GetFlag(), PushedAt: timeOf(reign.GetPushedAt()), Since: timeOf(reign.GetSince()), Until: timeOf(reign.GetUntil()),
			Peak: reign.GetPeak(), Share: reign.GetShare(), TookFrom: reign.GetTookFrom(), TookFromShare: reign.GetTookFromShare(),
			LostTo: reign.GetLostTo(),
		})
	}
	for _, contender := range written.GetContenders() {
		saga.Contenders = append(saga.Contenders, posts.Contender{
			Flag: contender.GetFlag(), Since: timeOf(contender.GetSince()), Until: timeOf(contender.GetUntil()), Peak: contender.GetPeak(),
			Share: contender.GetShare(),
		})
	}
	return saga
}

func listsOf(written *clipsv1.Lists) posts.Lists {
	lists := posts.Lists{FoughtSince: timeOf(written.GetFoughtSince())}
	for _, entry := range written.GetFightTheMost() {
		lists.FightTheMost = append(lists.FightTheMost, posts.FightEntry{
			Flag: entry.GetFlag(), Took: int(entry.GetTook()), Lost: int(entry.GetLost()),
			Rival: entry.GetRival(), RivalTiles: int(entry.GetRivalTiles()), Country: entry.GetCountry(),
		})
	}
	for _, entry := range written.GetFarFromHome() {
		lists.FarFromHome = append(lists.FarFromHome, posts.FarLandEntry{
			Flag: entry.GetFlag(), Country: entry.GetCountry(), Tiles: int(entry.GetTiles()), Km: int(entry.GetKm()),
		})
	}
	for _, entry := range written.GetBiggestEmpires() {
		lists.BiggestEmpires = append(lists.BiggestEmpires, posts.EmpireEntry{
			Flag: entry.GetFlag(), Tiles: int(entry.GetTiles()), Share: entry.GetShare(), Country: entry.GetCountry(),
		})
	}
	return lists
}

func pathOf(written *clipsv1.Path) posts.Path {
	path := posts.Path{Flag: written.GetFlag(), Marks: make([]posts.PathMark, 0, len(written.GetMarks()))}
	for _, mark := range written.GetMarks() {
		path.Marks = append(path.Marks, posts.PathMark{At: timeOf(mark.GetAt()), TilesByContinent: countsOf(mark.GetTilesByContinent())})
	}
	return path
}

// The zero time is unset.
func sinceOf(at time.Time) *timestamppb.Timestamp {
	if at.IsZero() {
		return nil
	}
	return timestamppb.New(at)
}

// Unset is the zero time, never 1970.
func timeOf(written *timestamppb.Timestamp) time.Time {
	if written == nil {
		return time.Time{}
	}
	return written.AsTime()
}

func fightersOf(written []*clipsv1.TopFighter) []posts.Fighter {
	if len(written) == 0 {
		return nil
	}
	fighters := make([]posts.Fighter, 0, len(written))
	for _, fighter := range written {
		fighters = append(fighters, posts.Fighter{
			Number: posts.FighterNumber(fighter.GetNumber()), Name: fighter.GetName(), Took: int(fighter.GetTook()),
		})
	}
	return fighters
}

func countsOf(written map[string]uint32) map[string]int {
	counts := make(map[string]int, len(written))
	for code, count := range written {
		counts[code] = int(count)
	}
	return counts
}

// A story as the generator's --story takes it: a clips.v1.Pick in protojson.
func StoryJSON(story posts.Story) ([]byte, error) {
	fighters := make([]uint32, 0, len(story.Fighters))
	for _, number := range story.Fighters {
		fighters = append(fighters, uint32(number)) //nolint:gosec // a number of the cast, from 1.
	}
	ranks := make([]*clipsv1.Rank, 0, len(story.Ranks))
	for _, rank := range story.Ranks {
		ranks = append(ranks, &clipsv1.Rank{Code: rank.Code, Line: rank.Line})
	}
	written, err := protojson.MarshalOptions{UseProtoNames: false}.Marshal(&clipsv1.Pick{
		Front: uint32(story.Front), Tour: uint32(story.Tour), Place: uint32(story.Place), Seasonal: uint32(story.Seasonal), //nolint:gosec // from 1, a few dozen at most.
		Saga: uint32(story.Saga), Since: sinceOf(story.Since), //nolint:gosec // from 1, a few dozen at most.
		Kind: string(story.Kind), Attacker: story.Attacker, Rival: story.Rival, TakenFrom: story.TakenFrom,
		Countries: story.Countries, Continent: story.Continent, Team: story.Team,
		Headline: story.Headline, Teasers: story.Teasers, Line: story.Line, Call: story.Call, CallFlags: story.CallFlags, Anthem: story.Anthem,
		Look:     string(story.Look),
		Fighters: fighters,
		// The control is no experiment, and speaks English with no hook: none of the three is written.
		Experiment: string(story.Experiment), Hook: story.Hook, Language: languageOf(story),
		List: string(story.List), Ranks: ranks,
		Script: scriptOf(story.Script),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to write the story: %w", err)
	}
	return written, nil
}

// None for a clip with no voice, so its pick is written as before the war report.
func scriptOf(script posts.Script) *clipsv1.Script {
	if !script.Voiced() {
		return nil
	}
	phases := make([]uint32, 0, len(script.Phases))
	for _, phase := range script.Phases {
		phases = append(phases, uint32(phase)) //nolint:gosec // a phase is from 1 to 4, checked by the domain.
	}
	return &clipsv1.Script{Title: script.Title, Lines: script.Lines, Phases: phases}
}

// English is left out, so a control pick is written as before the lab.
func languageOf(story posts.Story) string {
	if story.Language == posts.English {
		return ""
	}
	return story.Language
}

type Folder string

var ErrNoVideo = errors.New("a clip has no video beside it")

func (f Folder) Rendered(_ context.Context) ([]posts.Clip, error) {
	described, err := filepath.Glob(filepath.Join(string(f), "*"+clipSuffix))
	if err != nil {
		return nil, fmt.Errorf("failed to list the clips: %w", err)
	}

	clips := make([]posts.Clip, 0, len(described))
	for _, path := range described {
		raw, err := os.ReadFile(path) //nolint:gosec // a file of the folder the operator of the job named.
		if err != nil {
			return nil, fmt.Errorf("failed to read a clip: %w", err)
		}

		var written clipsv1.Clip
		if err := decoder.Unmarshal(raw, &written); err != nil {
			return nil, fmt.Errorf("%s is not a clips.v1.Clip: %w", filepath.Base(path), err)
		}

		record, err := recordOf(written.GetRecord())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
		}

		video := strings.TrimSuffix(path, clipSuffix) + videoSuffix
		if _, err := os.Stat(video); err != nil {
			return nil, fmt.Errorf("%w: %s", ErrNoVideo, filepath.Base(video))
		}
		photos, err := photosOf(filepath.Dir(path), written.GetPhotos())
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
		}

		clip, err := posts.ClipSnapshot{
			Pick: posts.Pick(written.GetPick()), Title: written.GetTitle(), Key: keyOf(written.GetKey()),
			Teasers: written.GetTeasers(), Countries: countriesOf(written.GetCountries()),
			ContinentTag: written.GetContinentTag(), Attribution: written.GetCredit(), Video: posts.VideoFile(video),
			TeaserNames: written.GetTeaserNames(), Record: record,
			Seconds: written.GetRecord().GetCommon().GetDurationSeconds(),
			Cast:    written.GetCast(), Fighters: clipFightersOf(written.GetFighters()),
			Experiment: posts.ExperimentName(written.GetExperiment()),
			Photos:     photos, List: posts.ListName(written.GetList()),
		}.Restore()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
		clips = append(clips, clip)
	}
	return clips, nil
}

var ErrNoPhoto = errors.New("a carousel's photo is not beside it")

func photosOf(folder string, named []string) ([]posts.PhotoFile, error) {
	if len(named) == 0 {
		return nil, nil
	}
	photos := make([]posts.PhotoFile, 0, len(named))
	for _, name := range named {
		if name != filepath.Base(name) {
			return nil, fmt.Errorf("%w: %q is no file of the folder", ErrNoPhoto, name)
		}
		photo := filepath.Join(folder, name)
		if _, err := os.Stat(photo); err != nil {
			return nil, fmt.Errorf("%w: %s", ErrNoPhoto, name)
		}
		photos = append(photos, posts.PhotoFile(photo))
	}
	return photos, nil
}

func keyOf(written *clipsv1.StoryKey) posts.StoryKey {
	return posts.StoryKey{
		Flag: written.GetFlag(), Continent: written.GetContinent(), Angle: posts.Angle(written.GetAngle()), Round: written.GetRound(),
	}
}

// Kept as the generator wrote it, in protojson; none for a clip written before the generator kept one.
func recordOf(written *clipsv1.ClipRecord) (posts.ClipRecord, error) {
	if written == nil {
		return nil, nil
	}
	record, err := protojson.Marshal(written)
	if err != nil {
		return nil, fmt.Errorf("failed to keep what the clip was: %w", err)
	}
	return record, nil
}

// Kept as the generator wrote them, for the editor; none from a generator that writes none.
func factsOf(written *clipsv1.StoryFacts) (posts.StoryFacts, error) {
	if written == nil {
		return nil, nil
	}
	facts, err := protojson.Marshal(written)
	if err != nil {
		return nil, fmt.Errorf("failed to keep what a story is: %w", err)
	}
	return facts, nil
}

func clipFightersOf(written []*clipsv1.ClipFighter) []posts.ClipFighter {
	if len(written) == 0 {
		return nil
	}
	fighters := make([]posts.ClipFighter, 0, len(written))
	for _, fighter := range written {
		fighters = append(fighters, posts.ClipFighter{
			Number: posts.FighterNumber(fighter.GetNumber()), Name: fighter.GetName(), Flag: fighter.GetFlag(),
		})
	}
	return fighters
}

func countriesOf(written []*clipsv1.TaggedCountry) []posts.TaggedCountry {
	countries := make([]posts.TaggedCountry, 0, len(written))
	for _, country := range written {
		countries = append(countries, posts.TaggedCountry{Code: country.GetCode(), Tag: country.GetTag()})
	}
	return countries
}
