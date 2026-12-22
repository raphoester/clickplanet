// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {cleanup, render, screen, within} from "@testing-library/react"
import {PlayerTitle, TitleTrack} from "../../backends/progression.ts"
import TrackPath from "./TrackPath.tsx"
import {filledOf} from "./titleArt.ts"

afterEach(cleanup)

const rank = (id: string, name: string, number: number): PlayerTitle =>
    ({id, name, rank: {trackId: "conquest", trackName: "Conquest", number, count: 3}})

const conquest = (progress: number, earned: number): TitleTrack => ({
    id: "conquest", name: "Conquest", progress, steps: [
        {title: rank("settler", "Settler", 1), threshold: 100, earned: earned >= 1},
        {title: rank("raider", "Raider", 2), threshold: 1_000, earned: earned >= 2},
        {title: rank("warlord", "Warlord", 3), threshold: 10_000, earned: earned >= 3},
    ],
})

describe("filledOf", () => {
    it("fills nothing before the first rank", () => {
        expect(filledOf(conquest(40, 0))).toBe(0)
    })

    it("fills up to the last rank held, then the share of the way to the next", () => {
        expect(filledOf(conquest(550, 1))).toBeCloseTo(0.25)
        expect(filledOf(conquest(1_000, 2))).toBeCloseTo(0.5)
    })

    it("fills the whole bar once every rank is held", () => {
        expect(filledOf(conquest(12_000, 3))).toBe(1)
    })

    it("goes no further than the next rank, whatever the progress says", () => {
        expect(filledOf(conquest(5_000, 1))).toBeCloseTo(0.5)
    })
})

describe("TrackPath", () => {
    it("says how far the next rank is, and marks it as the current step", () => {
        render(<TrackPath track={conquest(140, 1)}/>)

        const track = screen.getByRole("region", {name: "Conquest"})
        expect(within(track).getByText("860 tiles to Raider")).toBeDefined()
        const steps = within(track).getAllByRole("listitem")
        expect(steps.map((step) => step.getAttribute("aria-current"))).toEqual([null, "step", null])
        expect(within(steps[2]).getByText((10_000).toLocaleString() + " tiles")).toBeDefined()
    })

    it("counts a streak in days", () => {
        render(<TrackPath track={{
            id: "devotion", name: "Devotion", progress: 12, steps: [
                {title: {id: "loyal", name: "Loyal"}, threshold: 7, earned: true},
                {title: {id: "devoted", name: "Devoted"}, threshold: 30, earned: false},
            ],
        }}/>)

        expect(screen.getByText("Day 12 · 18 more to Devoted")).toBeDefined()
        expect(screen.getByText("30 days in a row")).toBeDefined()
    })

    it("counts the chat in messages", () => {
        render(<TrackPath track={{
            id: "chatter", name: "Chatter", progress: 140, steps: [
                {title: {id: "talker", name: "Talker"}, threshold: 100, earned: true},
                {title: {id: "chatterbox", name: "Chatterbox"}, threshold: 1_000, earned: false},
            ],
        }}/>)

        expect(screen.getByText("860 messages to Chatterbox")).toBeDefined()
        expect(screen.getByText((1_000).toLocaleString() + " messages")).toBeDefined()
    })

    it("counts bombs, boxes, fortified tiles, right answers and missions, one or many", () => {
        const track = (id: string, progress: number, threshold: number) => ({
            id, name: id, progress, steps: [{title: {id: `${id}-1`, name: "Next"}, threshold, earned: false}],
        })

        render(<>
            <TrackPath track={track("bombs", 0, 1)}/>
            <TrackPath track={track("loot", 8, 10)}/>
            <TrackPath track={track("defense", 40, 100)}/>
            <TrackPath track={track("quiz", 9, 10)}/>
            <TrackPath track={track("missions", 0, 25)}/>
        </>)

        expect(screen.getByText("1 bomb to Next")).toBeDefined()
        expect(screen.getByText("2 boxes to Next")).toBeDefined()
        expect(screen.getByText("60 fortified tiles to Next")).toBeDefined()
        expect(screen.getByText("1 right answer to Next")).toBeDefined()
        expect(screen.getByText("100 fortified tiles")).toBeDefined()
        expect(screen.getByText("25 missions to Next")).toBeDefined()
        expect(screen.getByText("25 missions")).toBeDefined()
    })

    it("counts the fish in words, never in digits", () => {
        const fish = (id: string, name: string, number: number): PlayerTitle =>
            ({id, name, rank: {trackId: "fish", trackName: "Fish", number, count: 4}})
        render(<TrackPath track={{
            id: "fish", name: "Fish", progress: 14_300_000_000, steps: [
                {title: fish("fisherman", "Fisherman", 1), threshold: 1_000_000_000, earned: true},
                {title: fish("fish_killer", "Fish Killer", 2), threshold: 100_000_000_000, earned: false},
                {title: fish("fish_terminator", "Fish Terminator", 3), threshold: 1_000_000_000_000, earned: false},
                {title: fish("sushi_boss", "Sushi Boss", 4), threshold: 10_000_000_000_000, earned: false},
            ],
        }}/>)

        expect(screen.getByText("86 billion fish to Fish Killer")).toBeDefined()
        expect(screen.getAllByRole("listitem").map((step) => step.lastChild?.textContent))
            .toEqual(["1 billion fish", "100 billion fish", "1 trillion fish", "10 trillion fish"])
    })

    const voidTrack: TitleTrack = {
        id: "void", name: "The Void", progress: 4_999, steps: [
            {title: {id: "void_scout", name: "Void Scout"}, threshold: 500, earned: true},
            {title: {id: "void_striker", name: "Void Striker"}, threshold: 5_000, earned: false},
            {title: {id: "void_hunter", name: "Void Hunter"}, threshold: 50_000, earned: false},
            {title: {id: "void_slayer", name: "Void Slayer"}, threshold: 250_000, earned: false},
            {title: {id: "void_reaper", name: "Void Reaper"}, threshold: 1_500_000, earned: false},
        ],
    }

    it("counts direct hits on the Void and shows how many are left to the next rank", () => {
        render(<TrackPath track={voidTrack}/>)

        expect(screen.getByText("500 direct hits")).toBeDefined()
        expect(screen.getByText("1 direct hit to Void Striker")).toBeDefined()
        expect(screen.getByText((1_500_000).toLocaleString() + " direct hits")).toBeDefined()
    })

    it("keeps a Void Striker earned before the threshold rose and counts actual hits towards Hunter", () => {
        const track = {...voidTrack, progress: 1_000, steps: voidTrack.steps.map((step, i) => ({...step, earned: i < 2}))}
        render(<TrackPath track={track}/>)

        expect(filledOf(track)).toBe(0.25)
        expect(screen.getByText((49_000).toLocaleString() + " direct hits to Void Hunter")).toBeDefined()
    })

    it("says nothing is left once every rank is held", () => {
        render(<TrackPath track={conquest(12_000, 3)}/>)

        expect(screen.queryByText(/ to /)).toBeNull()
        expect(screen.getAllByRole("listitem").every((step) => step.getAttribute("aria-current") === null)).toBe(true)
    })
})
