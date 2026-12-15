// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {cleanup, render} from "@testing-library/react"
import {PlayerTitle} from "../../backends/progression.ts"
import TitleEmblem from "./TitleEmblem.tsx"
import {metalOf, pictureOf, seasonOf} from "./titleArt.ts"

afterEach(cleanup)

const RANKS = [
    "settler", "raider", "warlord", "conqueror", "warmaster", "loyal", "devoted", "unbroken", "talker", "chatterbox", "socialite",
    "icon", "guard", "defender", "protector", "warden", "bomber", "blaster", "wrecker", "destroyer", "looter", "hunter", "pirate",
    "captain", "student", "expert", "professor", "genius", "rookie", "agent", "operative", "spymaster", "fisherman",
    "fish_killer", "fish_terminator", "sushi_boss", "og", "halloween_2026",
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

    it("greys a locked medal and hangs a padlock on it", () => {
        expect(emblem(named("warlord")).querySelector(".title-emblem-padlock")).toBeNull()

        const locked = emblem(named("warlord"), true)
        expect(locked.querySelector(".title-emblem-locked .title-emblem-padlock")).not.toBeNull()
    })
})
