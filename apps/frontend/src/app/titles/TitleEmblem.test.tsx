// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {cleanup, render} from "@testing-library/react"
import {PlayerTitle} from "../../backends/progression.ts"
import TitleEmblem from "./TitleEmblem.tsx"
import TitleBanner from "./TitleBanner.tsx"
import TitleBadge from "./TitleBadge.tsx"
import {metalOf, pictureOf, seasonOf} from "./titleArt.ts"

afterEach(cleanup)

const VOID_RANKS = ["void_scout", "void_striker", "void_hunter", "void_slayer", "void_reaper"]
const RANKS = [
    "settler", "raider", "warlord", "conqueror", "warmaster", "loyal", "devoted", "unbroken", "talker", "chatterbox", "socialite",
    "icon", "guard", "defender", "protector", "warden", "bomber", "blaster", "wrecker", "destroyer", "looter", "hunter", "pirate",
    "captain", "student", "expert", "professor", "genius", "rookie", "agent", "operative", "spymaster", "fisherman",
    "fish_killer", "fish_terminator", "sushi_boss", ...VOID_RANKS, "og", "halloween_2026",
]
const SEASON = [
    "gold", "silver", "bronze", "top_1", "top_2", "top_3", "battle_top_1", "battle_top_2", "battle_top_3", "veteran",
].map((kind) => `season_3_${kind}`)

const emblem = (title: PlayerTitle, locked = false) => render(<TitleEmblem title={title} size={56} locked={locked}/>).container
const word = (title: PlayerTitle) => emblem(title).querySelector("text")?.textContent
const named = (id: string) => ({id, name: id})

describe("TitleEmblem", () => {
    it("has one picture of its own for every title", () => {
        const pictures = [...RANKS, ...SEASON].map((id) => pictureOf(named(id)))

        expect(pictures.every((picture) => picture.known)).toBe(true)
        expect(new Set(pictures.map((picture) => picture.url)).size).toBe(pictures.length)
    })

    it("writes the first letter of a title this build has no picture for on a blank medal", () => {
        expect(word({id: "grand_warmaster", name: "Grand Warmaster"})).toBe("G")
        expect(word({id: "unknown", name: "Unknown"})).toBe("U")
        expect(word(named("settler"))).toBeUndefined()
    })

    it("writes a season's number on its titles, a season to come too", () => {
        expect(word(named("season_0_silver"))).toBe("S0")
        expect(word(named("season_12_battle_top_1"))).toBe("S12")
        expect(pictureOf(named("season_1_gold"))).toEqual(pictureOf(named("season_2_gold")))
        expect(word(named("season_1_platinum"))).toBe("s")
    })

    it("reads a season title's metal from its place", () => {
        expect(metalOf(named("season_1_gold"))).toBe("gold")
        expect(metalOf(named("season_2_battle_top_3"))).toBe("bronze")
        expect(metalOf(named("season_1_veteran"))).toBe("platinum")
        expect(seasonOf(named("season_01_gold"))).toBeUndefined()
        expect(seasonOf(named("season_1_platinum"))).toBeUndefined()
    })

    it.each([14, 18, 20, 22, 24])("keeps the worn title's symbol at %ipx, including gold at rank two", (size) => {
        const rank = {trackId: "conquest", trackName: "Conquest", count: 5}
        const titles = ["settler", "raider", "warlord", "conqueror"].map((id, i) =>
            ({...named(id), rank: {...rank, number: i + 1}}))
        titles.push({...named("devoted"), rank: {trackId: "devotion", trackName: "Devotion", number: 2, count: 3}})

        for (const title of titles) {
            expect(pictureOf(title, size)).toEqual(pictureOf(title))
        }
    })

    it("keeps seasonal and unknown badges on their usual artwork at chat size", () => {
        expect(pictureOf(named("season_3_gold"), 20)).toEqual(pictureOf(named("season_3_gold")))
        expect(pictureOf(named("unknown"), 20).known).toBe(false)
    })

    it("uses all five metals in order for the Void", () => {
        expect(VOID_RANKS.map((id) => metalOf(named(id)))).toEqual(["bronze", "silver", "gold", "platinum", "max"])
    })

    it("gives every maximum rank its own small artwork", () => {
        const maxima = RANKS.filter((id) => metalOf(named(id)) === "max")
        expect(maxima).toHaveLength(10)
        for (const id of maxima) {
            expect(pictureOf(named(id), 20).url).toContain(`/small/${id}.svg`)
        }
    })

    it("describes the compact pin with the full localized rank", () => {
        const title = {...named("raider"), rank: {trackId: "conquest", trackName: "Conquest", number: 2, count: 5}}
        const {getByRole} = render(<TitleBadge title={title}/>)
        const badge = getByRole("img", {name: "raider", description: "Rank 2 of 5 · Conquest"})
        expect(badge.title).toBe("raider · Rank 2 of 5 · Conquest")
    })

    it("shows filled and remaining stars only on track banners", () => {
        const title = {...named("conqueror"), rank: {trackId: "conquest", trackName: "Conquest", number: 4, count: 5}}
        const {container, rerender} = render(<TitleBanner title={title}/>)
        expect(container.querySelectorAll(".title-stars svg")).toHaveLength(5)
        expect(container.querySelectorAll(".title-star-off")).toHaveLength(1)
        rerender(<TitleBanner title={named("og")}/>)
        expect(container.querySelector(".title-stars")).toBeNull()
    })

    it("keeps the original art under a lock so the next reward is visible", () => {
        expect(emblem(named("warlord")).querySelector(".title-emblem-padlock")).toBeNull()

        const locked = emblem(named("warlord"), true)
        expect(locked.querySelector(".title-emblem-locked .title-emblem-padlock")).not.toBeNull()
        expect(locked.querySelector(".title-emblem-picture")?.getAttribute("src")).toBe(pictureOf(named("warlord")).url)
    })
})
