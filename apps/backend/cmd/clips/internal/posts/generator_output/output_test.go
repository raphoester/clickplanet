package generator_output_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts"
	"github.com/raphoester/clickplanet.lol-backend/cmd/clips/internal/posts/generator_output"
)

const (
	writtenFindings = `{
  "since": "2026-10-26T08:29:17Z",
  "until": "2026-10-26T20:29:17Z",
  "fronts": [
    {
      "scope": "tr",
      "since": "2026-10-26T15:03:00Z",
      "until": "2026-10-26T20:29:17Z",
      "tilesChanged": 9844,
      "captured": 9000,
      "countries": [
        {"code": "tr", "continent": "Middle East", "tiles": 2500, "changed": 6000, "holdersStart": {"tr": 2000}, "holdersEnd": {"fr": 1500, "tr": 900}, "takers": {"fr": 5000}}
      ],
      "flags": [
        {"code": "fr", "continent": "Europe", "took": 5000, "filled": 100, "lost": 3000, "tookFrom": {"tr": 4800}, "solidity": 0.86,
         "flippedByContinent": {"Middle East": 2400}, "fighters": [{"number": 1, "name": "BraveFox42", "took": 812}], "players": 7}
      ],
      "bombs": 3,
      "score": 3886.5,
      "phases": [
        {"since": "2026-10-26T15:03:00Z", "until": "2026-10-26T17:00:00Z", "leader": "fr", "took": 4000, "tookFrom": {"tr": 4000},
         "countries": {"tr": 4000}, "lost": 200, "othersTook": {"tr": 150}}
      ]
    }
  ],
  "tours": [
    {"flag": "fr", "since": "2026-10-26T08:29:17Z", "until": "2026-10-26T20:29:17Z", "took": 27992, "byContinent": {"Europe": 12000}, "tookFrom": {"dz": 8000}, "nextTook": 9000, "solidity": 0.95, "bombs": 12, "flippedByContinent": {"South Asia": 6246},
     "fighters": [{"number": 1, "name": "BraveFox42", "took": 4000}], "players": 3}
  ],
  "places": [
    {"kind": "continent", "continent": "South Asia", "tiles": 9600, "holder": "fr", "held": 6170, "share": 0.643, "rivals": {"dz": 1200}, "changed": 6000,
     "flippedByContinent": {"South Asia": 5200}, "fighters": [{"number": 2, "name": "Ада", "took": 30}], "players": 2}
  ],
  "sagas": [
    {"kind": "country", "code": "ru", "continent": "Europe", "tiles": 28527, "holder": "pw", "share": 0.91,
     "since": "2026-11-01T15:00:00Z", "until": "2026-11-10T14:00:00Z",
     "reigns": [
       {"flag": "ru", "since": "2026-11-03T04:00:00Z", "until": "2026-11-05T22:00:00Z", "peak": 0.99, "share": 0.49, "tookFrom": "ie", "tookFromShare": 0.42, "lostTo": "lv"},
       {"flag": "pw", "pushedAt": "2026-11-07T20:00:00Z", "since": "2026-11-07T21:00:00Z", "peak": 0.97, "share": 0.91, "tookFrom": "lv", "tookFromShare": 0.44}
     ],
     "contenders": [
       {"flag": "ru", "since": "2026-11-01T15:00:00Z", "until": "2026-11-07T21:00:00Z", "peak": 0.99},
       {"flag": "pw", "since": "2026-11-07T20:00:00Z", "peak": 0.97, "share": 0.91}
     ]}
  ],
  "paths": [
    {"flag": "pw", "marks": [{"at": "2026-11-01T15:00:00Z"}, {"at": "2026-11-10T14:00:00Z", "tilesByContinent": {"Europe": 25877}}]}
  ],
  "seasonal": [
    {"title": "PALAU WINS DAY 18", "key": {"flag": "pw", "continent": "the world", "angle": "round", "round": "0.18"}, "countries": ["pw", "dz"], "teasers": ["PALAU TAKES DAY 18"], "facts": {"kind": "round", "storyTilesChanged": 1200}}
  ],
  "names": {"fr": "France", "tr": "Turkey"},
  "continents": [{"name": "Europe", "flag": "eu", "tiles": 40225}, {"name": "Middle East", "tiles": 9000}],
  "anthems": ["eu", "fr", "tr"],
  "day": 25
}
`
	writtenClip = `{
  "pick": 2,
  "title": "FRANCE IS ATTACKING EUROPE",
  "key": {
    "flag": "fr",
    "continent": "Europe"
  },
  "teasers": [
    "FRANCE TAKES OVER EUROPE",
    "EUROPE IS UNDER ATTACK FROM FRANCE"
  ],
  "countries": [
    {
      "code": "fr",
      "tag": "france"
    },
    {
      "code": "de",
      "tag": "germany"
    }
  ],
  "continentTag": "europe",
  "credit": "Fida'i (instrumental) by Sounds Monarch, CC BY 3.0"
}
`
)

func write(t *testing.T, folder, name, content string) string {
	t.Helper()

	path := filepath.Join(folder, name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestTheFindingsAreEveryFrontTourPlaceSagaAndSeasonalStoryTheGeneratorWrote(t *testing.T) {
	file := write(t, t.TempDir(), "findings.json", writtenFindings)

	findings, err := generator_output.FindingsFile(file).Findings(t.Context())

	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 10, 26, 8, 29, 17, 0, time.UTC), findings.Since)
	assert.Equal(t, []posts.Front{{
		Scope: "tr", Since: time.Date(2026, 10, 26, 15, 3, 0, 0, time.UTC), Until: time.Date(2026, 10, 26, 20, 29, 17, 0, time.UTC),
		TilesChanged: 9844, Captured: 9000,
		Countries: []posts.FrontCountry{{
			Code: "tr", Continent: "Middle East", Tiles: 2500, Changed: 6000, HoldersStart: map[string]int{"tr": 2000},
			HoldersEnd: map[string]int{"fr": 1500, "tr": 900}, Takers: map[string]int{"fr": 5000},
		}},
		Flags: []posts.FrontFlag{{
			Code: "fr", Continent: "Europe", Took: 5000, Filled: 100, Lost: 3000, TookFrom: map[string]int{"tr": 4800}, Solidity: 0.86,
			FlippedByContinent: map[string]int{"Middle East": 2400},
			Fighters:           []posts.Fighter{{Number: 1, Name: "BraveFox42", Took: 812}}, Players: 7,
		}},
		Bombs: 3, Score: 3886.5,
		Phases: []posts.FrontPhase{{
			Since: time.Date(2026, 10, 26, 15, 3, 0, 0, time.UTC), Until: time.Date(2026, 10, 26, 17, 0, 0, 0, time.UTC), Leader: "fr",
			Took: 4000, TookFrom: map[string]int{"tr": 4000}, Countries: map[string]int{"tr": 4000}, Lost: 200,
			OthersTook: map[string]int{"tr": 150},
		}},
	}}, findings.Fronts)
	assert.Equal(t, []posts.Tour{{
		Flag: "fr", Since: findings.Since, Until: findings.Until, Took: 27992, ByContinent: map[string]int{"Europe": 12000},
		TookFrom: map[string]int{"dz": 8000}, NextTook: 9000, Solidity: 0.95, Bombs: 12, FlippedByContinent: map[string]int{"South Asia": 6246},
		Fighters: []posts.Fighter{{Number: 1, Name: "BraveFox42", Took: 4000}}, Players: 3,
	}}, findings.Tours)
	assert.Equal(t, []posts.Place{{
		Kind: posts.ContinentPlace, Continent: "South Asia", Tiles: 9600, Holder: "fr", Held: 6170, Share: 0.643,
		Rivals: map[string]int{"dz": 1200}, Changed: 6000, FlippedByContinent: map[string]int{"South Asia": 5200},
		Fighters: []posts.Fighter{{Number: 2, Name: "Ада", Took: 30}}, Players: 2,
	}}, findings.Places)
	hour := func(day, hour int) time.Time { return time.Date(2026, 11, day, hour, 0, 0, 0, time.UTC) }
	assert.Equal(t, []posts.Saga{{
		Kind: posts.CountryPlace, Code: "ru", Continent: "Europe", Tiles: 28527, Holder: "pw", Share: 0.91, Since: hour(1, 15), Until: hour(10, 14),
		Reigns: []posts.Reign{
			{Flag: "ru", Since: hour(3, 4), Until: hour(5, 22), Peak: 0.99, Share: 0.49, TookFrom: "ie", TookFromShare: 0.42, LostTo: "lv"},
			{Flag: "pw", PushedAt: hour(7, 20), Since: hour(7, 21), Peak: 0.97, Share: 0.91, TookFrom: "lv", TookFromShare: 0.44},
		},
		Contenders: []posts.Contender{
			{Flag: "ru", Since: hour(1, 15), Until: hour(7, 21), Peak: 0.99},
			{Flag: "pw", Since: hour(7, 20), Peak: 0.97, Share: 0.91},
		},
	}}, findings.Sagas)
	assert.Equal(t, []posts.Path{{Flag: "pw", Marks: []posts.PathMark{
		{At: hour(1, 15), TilesByContinent: map[string]int{}},
		{At: hour(10, 14), TilesByContinent: map[string]int{"Europe": 25877}},
	}}}, findings.Paths)
	require.Len(t, findings.Seasonal, 1)
	assert.Equal(t, "PALAU WINS DAY 18", findings.Seasonal[0].Title)
	assert.Equal(t, posts.StoryKey{Flag: "pw", Continent: "the world", Angle: posts.DayWon, Round: "0.18"}, findings.Seasonal[0].Key)
	assert.Equal(t, []string{"PALAU TAKES DAY 18"}, findings.Seasonal[0].Teasers)
	assert.JSONEq(t, `{"kind":"round","storyTilesChanged":1200}`, string(findings.Seasonal[0].Facts))
	assert.Equal(t, map[string]string{"fr": "France", "tr": "Turkey"}, findings.Names)
	assert.Equal(t, map[string]string{"Europe": "eu", "Middle East": ""}, findings.Continents)
	assert.Equal(t, map[string]int{"Europe": 40225, "Middle East": 9000}, findings.ContinentTiles)
	assert.Equal(t, []string{"eu", "fr", "tr"}, findings.Anthems)
	assert.Equal(t, 25, findings.Day)
}

func TestFindingsWithNothingFoundAreEmpty(t *testing.T) {
	file := write(t, t.TempDir(), "findings.json", "{}\n")

	findings, err := generator_output.FindingsFile(file).Findings(t.Context())

	require.NoError(t, err)
	assert.False(t, findings.Any())
}

func TestFindingsThatAreMissingOrAreNotFindingsAreAnError(t *testing.T) {
	folder := t.TempDir()

	_, err := generator_output.FindingsFile(filepath.Join(folder, "gone.json")).Findings(t.Context())
	require.Error(t, err)

	_, err = generator_output.FindingsFile(write(t, folder, "findings.json", "saved 8 fronts")).Findings(t.Context())
	require.ErrorContains(t, err, "are not a clips.v1.Findings")
}

func TestAStoryIsWrittenAsTheGeneratorsStoryFlagTakesIt(t *testing.T) {
	front, err := generator_output.StoryJSON(posts.Story{
		Front: 3, Kind: posts.Battle, Attacker: "fr", Rival: "tr", TakenFrom: []string{"tr"}, Countries: []string{"tr", "sy"}, Headline: "FRANCE VS TURKEY",
		Teasers: []string{"THE WAR FOR TURKEY"}, Line: "The battle for Turkey", Call: "PICK A SIDE", CallFlags: []string{"fr", "tr"}, Anthem: "fr",
		Look:     posts.PaintedFlags,
		Fighters: []posts.FighterNumber{2, 1},
	})
	require.NoError(t, err)
	seasonal, err := generator_output.StoryJSON(posts.Story{Seasonal: 1})
	require.NoError(t, err)
	saga, err := generator_output.StoryJSON(posts.Story{
		Saga: 2, Since: time.Date(2026, 11, 7, 19, 0, 0, 0, time.UTC), Attacker: "pw", Rival: "lv", Headline: "TINY PALAU CONQUERS RUSSIA", Teasers: []string{"RUSSIA FALLS TO PALAU"},
		Call: "TAKE RUSSIA BACK", CallFlags: []string{"ru"}, Anthem: "pw",
	})
	require.NoError(t, err)

	assert.JSONEq(t, `{"front":3,"kind":"battle","attacker":"fr","rival":"tr","takenFrom":["tr"],"countries":["tr","sy"],"headline":"FRANCE VS TURKEY","teasers":["THE WAR FOR TURKEY"],"line":"The battle for Turkey","call":"PICK A SIDE","callFlags":["fr","tr"],"anthem":"fr","look":"flags","fighters":[2,1]}`, string(front))
	assert.JSONEq(t, `{"seasonal":1}`, string(seasonal))
	assert.JSONEq(t, `{"saga":2,"since":"2026-11-07T19:00:00Z","attacker":"pw","rival":"lv","headline":"TINY PALAU CONQUERS RUSSIA","teasers":["RUSSIA FALLS TO PALAU"],"call":"TAKE RUSSIA BACK","callFlags":["ru"],"anthem":"pw"}`, string(saga))
}

func TestALabStoryIsWrittenWithItsExperimentItsHookAndALanguageOtherThanEnglish(t *testing.T) {
	lab, err := generator_output.StoryJSON(posts.Story{
		Front: 3, Kind: posts.Rout, Attacker: "de", TakenFrom: []string{"pl"}, Countries: []string{"pl"}, Headline: "POLSKA TRACI POLSKĘ",
		Teasers: []string{"NIEMCY ZABIERAJĄ POLSKĘ"}, Call: "BROŃ POLSKI", CallFlags: []string{"pl"}, Look: posts.Dive,
		Experiment: "call-to-arms", Hook: "POLACY, GDZIE JESTEŚCIE?", Language: "pl",
	})
	require.NoError(t, err)
	english, err := generator_output.StoryJSON(posts.Story{
		Front: 3, Kind: posts.Invasion, Attacker: "hu", Countries: []string{"id"}, Headline: "HUNGARY INVADES INDONESIA",
		Teasers: []string{"INDONESIA FALLS TO HUNGARY"}, Call: "DEFEND INDONESIA", Look: posts.Dive,
		Experiment: "far-invasion", Hook: "WHY IS HUNGARY IN INDONESIA?", Language: posts.English,
	})
	require.NoError(t, err)

	assert.JSONEq(t, `{"front":3,"kind":"rout","attacker":"de","takenFrom":["pl"],"countries":["pl"],"headline":"POLSKA TRACI POLSKĘ","teasers":["NIEMCY ZABIERAJĄ POLSKĘ"],"call":"BROŃ POLSKI","callFlags":["pl"],"look":"dive","experiment":"call-to-arms","hook":"POLACY, GDZIE JESTEŚCIE?","language":"pl"}`, string(lab))
	assert.JSONEq(t, `{"front":3,"kind":"invasion","attacker":"hu","countries":["id"],"headline":"HUNGARY INVADES INDONESIA","teasers":["INDONESIA FALLS TO HUNGARY"],"call":"DEFEND INDONESIA","look":"dive","experiment":"far-invasion","hook":"WHY IS HUNGARY IN INDONESIA?"}`, string(english), "English is left out")
}

func TestAWarReportIsWrittenWithWhatItsVoiceSays(t *testing.T) {
	report, err := generator_output.StoryJSON(posts.Story{
		Saga: 5, Since: time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC), Attacker: "pw", Headline: "PALAU RULES RUSSIA", Teasers: []string{"RUSSIA IS PALAU'S"},
		Call: "TAKE RUSSIA BACK", Experiment: "war-report", Language: posts.English,
		Script: posts.Script{Title: "DAY 25: PALAU STILL RULES RUSSIA", Lines: []string{"Day twenty five.", "Palau still rules Russia."}},
	})
	require.NoError(t, err)

	assert.JSONEq(t, `{"saga":5,"since":"2026-11-18T00:00:00Z","attacker":"pw","headline":"PALAU RULES RUSSIA","teasers":["RUSSIA IS PALAU'S"],"call":"TAKE RUSSIA BACK","experiment":"war-report","script":{"title":"DAY 25: PALAU STILL RULES RUSSIA","lines":["Day twenty five.","Palau still rules Russia."]}}`, string(report))
}

func TestAWarReportInPhasesIsWrittenWithThePhaseEachLineTells(t *testing.T) {
	report, err := generator_output.StoryJSON(posts.Story{
		Front: 1, Kind: posts.Battle, Attacker: "it", Rival: "tr", Countries: []string{"gr"}, Headline: "ITALY TAKES GREECE",
		Experiment: "war-report-phased", Language: posts.English,
		Script: posts.Script{Title: "DAY 3: ITALY TAKES GREECE", Lines: []string{"Turkey stormed in.", "Then Italy came."}, Phases: []int{1, 2}},
	})
	require.NoError(t, err)

	assert.JSONEq(t, `{"front":1,"kind":"battle","attacker":"it","rival":"tr","countries":["gr"],"headline":"ITALY TAKES GREECE","experiment":"war-report-phased","script":{"title":"DAY 3: ITALY TAKES GREECE","lines":["Turkey stormed in.","Then Italy came."],"phases":[1,2]}}`, string(report))
}

func TestAClipKeepsTheExperimentItWasWrittenFor(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "clip-1.json", strings.Replace(writtenClip, `"pick": 2,`, `"pick": 1, "experiment": "far-invasion",`, 1))
	write(t, folder, "clip-1.mp4", "the video")

	clips, err := generator_output.Folder(folder).Rendered(t.Context())

	require.NoError(t, err)
	require.Len(t, clips, 1)
	assert.Equal(t, posts.ExperimentName("far-invasion"), clips[0].TakeSnapshot().Experiment)
}

func TestAFolderGivesEachClipWithItsVideo(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "clip-2.json", writtenClip)
	video := write(t, folder, "clip-2.mp4", "the video")
	write(t, folder, "clip-2.txt", "the caption, for a person")

	clips, err := generator_output.Folder(folder).Rendered(t.Context())

	require.NoError(t, err)
	require.Len(t, clips, 1)
	assert.Equal(t, posts.ClipSnapshot{
		Pick:    2,
		Title:   "FRANCE IS ATTACKING EUROPE",
		Key:     posts.StoryKey{Flag: "fr", Continent: "Europe"},
		Teasers: []string{"FRANCE TAKES OVER EUROPE", "EUROPE IS UNDER ATTACK FROM FRANCE"},
		Countries: []posts.TaggedCountry{
			{Code: "fr", Tag: "france"},
			{Code: "de", Tag: "germany"},
		},
		ContinentTag: "europe",
		Attribution:  "Fida'i (instrumental) by Sounds Monarch, CC BY 3.0",
		Video:        posts.VideoFile(video),
	}, clips[0].TakeSnapshot())
}

func TestAClipKeepsWhatItWasAndTheNamesOfItsTeasersAndOneWrittenBeforeThatHasNeither(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "clip-1.json", `{"pick": 1, "title": "FRANCE VS PALAU", "key": {"flag": "fr", "continent": "Europe"},
		"teasers": ["WAR FOR FRANCE: FRANCE VS PALAU", "FRANCE AND PALAU FIGHT FOR FRANCE"], "teaserNames": ["war-for", "fight-for"],
		"record": {"format": "globe-replay", "generator": "8dc31d2", "common": {"durationSeconds": 12.37, "music": "fr"},
		"globe": {"camera": "front", "tilesChanged": 1480}, "addedLater": true}}`)
	write(t, folder, "clip-1.mp4", "the video")
	write(t, folder, "clip-2.json", writtenClip)
	write(t, folder, "clip-2.mp4", "the video")

	clips, err := generator_output.Folder(folder).Rendered(t.Context())

	require.NoError(t, err)
	require.Len(t, clips, 2)
	named := clips[0].TakeSnapshot()
	assert.Equal(t, []string{"war-for", "fight-for"}, named.TeaserNames)
	assert.InDelta(t, 12.37, named.Seconds, 0)
	assert.JSONEq(t, `{"format": "globe-replay", "generator": "8dc31d2", "common": {"durationSeconds": 12.37, "music": "fr"},
		"globe": {"camera": "front", "tilesChanged": 1480}}`, string(named.Record))
	assert.Empty(t, clips[1].TakeSnapshot().TeaserNames)
	assert.Empty(t, clips[1].TakeSnapshot().Record)
	assert.Zero(t, clips[1].TakeSnapshot().Seconds)
}

func TestAFolderWithNoClipGivesNone(t *testing.T) {
	clips, err := generator_output.Folder(t.TempDir()).Rendered(t.Context())

	require.NoError(t, err)
	assert.Empty(t, clips)
}

func TestAClipWithNoVideoBesideItIsAnError(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "clip-2.json", writtenClip)

	_, err := generator_output.Folder(folder).Rendered(t.Context())

	require.ErrorIs(t, err, generator_output.ErrNoVideo)
	assert.ErrorContains(t, err, "clip-2.mp4")
}

func TestAClipTheGeneratorLeftAPartOutOfIsAnError(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "clip-1.json", `{"pick": 1, "title": "FRANCE IS ATTACKING EUROPE", "key": {"flag": "fr", "continent": "Europe"}}`)
	write(t, folder, "clip-1.mp4", "the video")

	_, err := generator_output.Folder(folder).Rendered(t.Context())

	require.ErrorIs(t, err, posts.ErrInvalidClip)
	assert.ErrorContains(t, err, "clip-1.json")
}

func TestAFileThatIsNotAClipIsAnError(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "clip-1.json", "not json")

	_, err := generator_output.Folder(folder).Rendered(t.Context())

	require.ErrorContains(t, err, "clip-1.json is not a clips.v1.Clip")
}

func TestAClipKeepsTheFightersItNamesAndTheirCast(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "clip-1.json", `{"pick": 1, "title": "FRANCE VS TURKEY", "key": {"flag": "fr", "continent": "Middle East"},
		"teasers": ["WAR FOR TURKEY"], "cast": "5f0c2a11-0b6d-4f7e-9a51-3f1f8f0c2a11",
		"fighters": [{"number": 1, "name": "BraveFox42", "flag": "fr"}, {"number": 2, "name": "Ankara55", "flag": "tr"}]}`)
	write(t, folder, "clip-1.mp4", "the video")

	clips, err := generator_output.Folder(folder).Rendered(t.Context())

	require.NoError(t, err)
	require.Len(t, clips, 1)
	named := clips[0].TakeSnapshot()
	assert.Equal(t, "5f0c2a11-0b6d-4f7e-9a51-3f1f8f0c2a11", named.Cast)
	assert.Equal(t, []posts.ClipFighter{{Number: 1, Name: "BraveFox42", Flag: "fr"}, {Number: 2, Name: "Ankara55", Flag: "tr"}}, named.Fighters)
}

func TestFightersOfNoCastAreAnError(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "clip-1.json", `{"pick": 1, "title": "FRANCE VS TURKEY", "key": {"flag": "fr", "continent": "Middle East"},
		"teasers": ["WAR FOR TURKEY"], "fighters": [{"number": 1, "name": "BraveFox42", "flag": "fr"}]}`)
	write(t, folder, "clip-1.mp4", "the video")

	_, err := generator_output.Folder(folder).Rendered(t.Context())

	require.ErrorIs(t, err, posts.ErrInvalidClip)
}

func TestTheFindingsHoldTheCarouselsThreeListsAsTheGeneratorRankedThem(t *testing.T) {
	file := write(t, t.TempDir(), "findings.json", `{"lists": {
  "fightTheMost": [{"flag": "fr", "took": 30000, "lost": 11200, "rival": "pw", "rivalTiles": 9000, "country": "fr"},
    {"flag": "tr", "lost": 20000, "rival": "fr", "rivalTiles": 8000, "country": "tr"}],
  "farFromHome": [{"flag": "hu", "country": "id", "tiles": 2100, "km": 10400}],
  "biggestEmpires": [{"flag": "pw", "tiles": 74000, "share": 0.28, "country": "ru"}],
  "foughtSince": "2026-10-23T20:29:17Z"
}}`)

	findings, err := generator_output.FindingsFile(file).Findings(t.Context())

	require.NoError(t, err)
	assert.Equal(t, posts.Lists{
		FightTheMost: []posts.FightEntry{
			{Flag: "fr", Took: 30000, Lost: 11200, Rival: "pw", RivalTiles: 9000, Country: "fr"},
			{Flag: "tr", Lost: 20000, Rival: "fr", RivalTiles: 8000, Country: "tr"},
		},
		FarFromHome:    []posts.FarLandEntry{{Flag: "hu", Country: "id", Tiles: 2100, Km: 10400}},
		BiggestEmpires: []posts.EmpireEntry{{Flag: "pw", Tiles: 74000, Share: 0.28, Country: "ru"}},
		FoughtSince:    time.Date(2026, 10, 23, 20, 29, 17, 0, time.UTC),
	}, findings.Lists)
}

func TestACarouselIsWrittenWithItsListItsCoverAndItsRanks(t *testing.T) {
	carousel, err := generator_output.StoryJSON(posts.Story{
		List: posts.FightTheMost, Hook: "THE 5 COUNTRIES THAT FIGHT THE MOST", Experiment: "carousel", Language: posts.English,
		Ranks: []posts.Rank{{Code: "fr", Line: "AGAINST PALAU"}, {Code: "tr", Line: "AGAINST FRANCE"}},
	})

	require.NoError(t, err)
	assert.JSONEq(t, `{"experiment":"carousel","hook":"THE 5 COUNTRIES THAT FIGHT THE MOST","list":"fight-the-most",`+
		`"ranks":[{"code":"fr","line":"AGAINST PALAU"},{"code":"tr","line":"AGAINST FRANCE"}]}`, string(carousel))
}

func TestACarouselGivesItsPhotosBesideItInTheirOrderWithItsList(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, "clip-1.json", strings.Replace(writtenClip, `"pick": 2,`,
		`"pick": 1, "experiment": "carousel", "list": "fight-the-most", "photos": ["clip-1-2.jpg", "clip-1-1.jpg"],`, 1))
	write(t, folder, "clip-1.mp4", "the slideshow")
	write(t, folder, "clip-1-1.jpg", "a photo")
	write(t, folder, "clip-1-2.jpg", "a photo")

	clips, err := generator_output.Folder(folder).Rendered(t.Context())

	require.NoError(t, err)
	require.Len(t, clips, 1)
	snapshot := clips[0].TakeSnapshot()
	assert.Equal(t, []posts.PhotoFile{
		posts.PhotoFile(filepath.Join(folder, "clip-1-2.jpg")), posts.PhotoFile(filepath.Join(folder, "clip-1-1.jpg")),
	}, snapshot.Photos)
	assert.Equal(t, posts.FightTheMost, snapshot.List)
}

func TestACarouselMissingAPhotoOrNamingAFileElsewhereIsAnError(t *testing.T) {
	for name, photos := range map[string]string{"missing": `["clip-1-1.jpg", "clip-1-2.jpg"]`, "elsewhere": `["../clip-1-1.jpg"]`} {
		folder := t.TempDir()
		write(t, folder, "clip-1.json", strings.Replace(writtenClip, `"pick": 2,`, `"pick": 1, "list": "fight-the-most", "photos": `+photos+`,`, 1))
		write(t, folder, "clip-1.mp4", "the slideshow")
		write(t, folder, "clip-1-1.jpg", "a photo")

		_, err := generator_output.Folder(folder).Rendered(t.Context())

		assert.ErrorIs(t, err, generator_output.ErrNoPhoto, name)
	}
}
