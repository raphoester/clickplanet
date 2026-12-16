// @vitest-environment jsdom
import {cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import {afterEach, describe, expect, it, vi} from "vitest"
import {deliverShare} from "../../share/deliverShare.ts"
import type {Province} from "../loop/province.ts"
import {recordImage} from "./record.ts"
import Result from "./Result.tsx"
import {FLAG_HZ, FLAG_RULES} from "./types.ts"

vi.mock("./record.ts", () => ({recordImage: vi.fn(async () => new Blob(["png"], {type: "image/png"}))}))
vi.mock("../../share/deliverShare.ts", () => ({
    deliveriesOffered: () => ["download"], deliverShare: vi.fn(async () => "downloaded"),
}))
vi.mock("../plane/PlaneScreen.tsx", () => ({BACK_ARM_MS: 1000}))

const arena = {
    setup: {teams: ["fr", "de"], teamOf: [0, 1], rules: FLAG_RULES},
    colours: ["blue", "orange"], province: {unit: 0.001} as Province, name: "Ohio",
}
const flagTrail = [{x: 3, y: 4}, {x: 6, y: 8}]
const first = {country: "de", tiles: 210, kills: 120, deaths: 2, flagTrail}

describe("the record on a Flag Chase result", () => {
    afterEach(() => {
        cleanup()
        vi.clearAllMocks()
    })

    it("keeps all teams on the winner's scale even above the match duration and when changing records", () => {
        const teams = ["bg", "br", "jp", "de"]
        const scores = [125.7, 103.2, 82.2, 42.7]
        const standings = teams.map((country, i) => ({country, tiles: Math.round(scores[i] * FLAG_HZ), kills: 0, deaths: 0}))
        const match = {...arena, setup: {...arena.setup, teams}, colours: ["white", "green", "red", "gold"]}
        render(<Result arena={match} own={0} standings={standings} onDone={vi.fn()}/>)
        for (const country of ["Bulgaria", "Brazil"]) {
            fireEvent.click(screen.getByText(country))
            const bars = document.querySelectorAll<HTMLElement>(".finish-track > span")
            expect(bars).toHaveLength(4)
            bars.forEach((bar, i) => expect(parseFloat(bar.style.width)).toBeCloseTo(100 * scores[i] / scores[0]))
        }
    })

    it("offers the winning flight to a pilot who never held the hook and cannot share a stale flag", async () => {
        render(<Result arena={arena} own={0} standings={[first, {country: "fr", tiles: 0, kills: 0, deaths: 0}]} onDone={vi.fn()}/>)
        const download = await screen.findByRole("button", {name: /download|save/i})
        expect(recordImage).toHaveBeenCalledWith(arena.province, arena.setup, {team: 1, trail: flagTrail},
            expect.objectContaining({title: "Flag Chase", province: "Ohio", country: "Germany", length: expect.stringMatching(/32\s*km/)}))
        fireEvent.click(download)
        expect(deliverShare).toHaveBeenCalledWith("download", expect.objectContaining({name: "clickplanet-flag-chase.png", type: "image/png"}), "Flag Chase")
        fireEvent.click(screen.getByText("France"))
        await waitFor(() => expect(screen.queryByRole("button", {name: /download|save/i})).toBeNull())
        expect(recordImage).toHaveBeenCalledTimes(1)
    })

    it("keeps a spectator's chosen ribbon and reports the decisive team interceptions", async () => {
        const second = {...first, country: "fr", deaths: 1, flagTrail: [{x: 7, y: 9}]}
        render(<Result arena={arena} standings={[first, second]} onDone={vi.fn()}/>)
        expect(screen.getByText(/Most interceptions win/)).toBeTruthy()
        fireEvent.click(screen.getByText("France"))
        await screen.findByRole("button", {name: /download|save/i})
        expect(recordImage).toHaveBeenLastCalledWith(arena.province, arena.setup, {team: 0, trail: second.flagTrail},
            expect.objectContaining({country: "France"}))
    })
})
