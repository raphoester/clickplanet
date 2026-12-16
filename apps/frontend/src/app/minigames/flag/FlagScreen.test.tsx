// @vitest-environment jsdom
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import type {FlagMatch, MinigamesBackend} from "../../../backends/minigames.ts"
import {provinceOfGrid} from "../loop/province.ts"
import {useMinigames} from "../minigamesStore.ts"
import {TAKEOVER_SEQ} from "../plane/oneTab.ts"
import {FLAG_RULES} from "./types.ts"
import FlagScreen from "./FlagScreen.tsx"

vi.mock("@clickplanet/globe/terrain.ts", () => ({loadTerrain: async () => [0]}))
vi.mock("@clickplanet/globe/domain/latticeCells.ts", () => ({cellOf: () => 0, latticeFaces: vi.fn()}))
vi.mock("../../../i18n/load.ts", () => ({provinceNamesOf: async () => undefined}))
vi.mock("./colours.ts", () => ({flightColours: async () => ["blue", "red"]}))
vi.mock("./chart.ts", () => ({chart: () => vi.fn(), aim: vi.fn()}))
vi.mock("./stage.ts", () => ({createFlagStage: async () => ({draw: vi.fn(), project: vi.fn(), dispose: vi.fn()})}))
vi.mock("./sounds.ts", () => ({flagSounds: () => ({update: vi.fn(), resync: vi.fn(), finish: vi.fn(), dispose: vi.fn()})}))
vi.mock("./Result.tsx", () => ({default: () => null}))

const board = Promise.resolve({urls: {terrain: ""}, lattice: {cols: 1}} as BoardAsset)
const match: FlagMatch = {
    game: "flag", matchId: "chase", board: "earth-2", provinceId: 55, watching: false, pilot: 0, heard: 8,
    teams: ["fr", "it"], pilots: [{team: 0, accountId: "a"}, {team: 1, accountId: "b"}],
    grid: {centre: {x: 0, y: 0, z: 1}, unit: 0.001, cells: Array.from({length: 400}, (_, i) => i), x0: -10, y0: -8, cols: 20, rows: 20},
    time: 0, trail: [], rules: FLAG_RULES,
    state: {
        carrier: -1, hook: {x: 0, y: 0}, safeUntil: 0, streak: 0, halfWidth: 0.95, trailCount: 0,
        pilots: [-3, 3].map(x => ({
            x, y: 0, heading: 0, want: 0, boosted: false, side: 0, spinUntil: 0, gustCharges: 1, steals: 0, interceptions: 0,
        })),
        scores: [0, 1].map(() => ({ticks: 0, best: 0, interceptions: 0})),
    },
}
const send = vi.fn<MinigamesBackend["sendFlagInputs"]>(() => new Promise(resolve => setTimeout(resolve, 42)))
const backend: MinigamesBackend = {
    follow: vi.fn(), watch: vi.fn(), joinPractice: vi.fn(), leavePractice: vi.fn(),
    sendInputs: vi.fn(), sendLoopInputs: vi.fn(), sendFlagInputs: send,
    reportMatchStats: vi.fn(),
}
const props = {match, board, backend, onDone: vi.fn()}
const commands = () => send.mock.calls.flatMap(([, batch]) => batch)
const ping = () => document.querySelector(".fc-ping")
const advance = async (ms: number) => act(async () => { await vi.advanceTimersByTimeAsync(ms) })

let visible: DocumentVisibilityState
const channels: Channel[] = []
class Channel {
    constructor() { channels.push(this) }
    postMessage = vi.fn()
    close = vi.fn()
    onmessage?: (event: MessageEvent) => void
}

describe("Flag Chase in the active tab", () => {
    beforeEach(() => {
        vi.useFakeTimers({toFake: [
            "Date", "performance", "requestAnimationFrame", "cancelAnimationFrame",
            "setTimeout", "clearTimeout", "setInterval", "clearInterval",
        ]})
        visible = "visible"
        vi.spyOn(document, "visibilityState", "get").mockImplementation(() => visible)
        vi.stubGlobal("BroadcastChannel", Channel)
        send.mockClear()
        channels.length = 0
    })

    afterEach(() => {
        cleanup()
        useMinigames.getState().close()
        vi.restoreAllMocks()
        vi.unstubAllGlobals()
        vi.useRealTimers()
    })

    it("leaves a hidden join idle, then reclaims exactly once and shows the measured ping", async () => {
        visible = "hidden"
        const view = render(<FlagScreen {...props}/>)
        await advance(750)
        expect(screen.getByRole("alert")).toBeTruthy()
        expect(channels[0].postMessage).not.toHaveBeenCalled()
        expect(send).not.toHaveBeenCalled()
        expect(ping()).toBeNull()

        visible = "visible"
        fireEvent(document, new Event("visibilitychange"))
        expect(screen.queryByRole("alert")).toBeNull()
        expect(channels[0].postMessage).toHaveBeenCalledTimes(1)
        await advance(650)
        expect(commands()[0].seq).toBe(match.heard + TAKEOVER_SEQ + 1)
        expect(ping()?.textContent).toContain("42 ms")
        expect(ping()?.getAttribute("data-quality")).toBe("good")

        view.unmount()
        expect(channels[0].close).toHaveBeenCalledOnce()
        fireEvent(document, new Event("visibilitychange"))
        expect(channels[0].postMessage).toHaveBeenCalledTimes(1)
    })

    it("drops queued steering and bonus taps on takeover and can reclaim manually", async () => {
        const view = render(<FlagScreen {...props}/>)
        await advance(50)
        await advance(600)
        expect(ping()).not.toBeNull()
        fireEvent.keyDown(window, {code: "ArrowUp"})
        fireEvent.keyDown(window, {code: "Digit1"})
        const data = {matchId: match.matchId, at: Date.now() + 1, tab: "another"}
        act(() => channels[0].onmessage?.(new MessageEvent("message", {data})))
        expect(ping()).toBeNull()
        const calls = send.mock.calls.length
        await advance(1500)
        expect(send).toHaveBeenCalledTimes(calls)
        fireEvent.click(screen.getByRole("alert").querySelector("button")!)
        expect(channels[0].postMessage).toHaveBeenCalledTimes(2)
        expect(screen.queryByRole("alert")).toBeNull()
        await advance(600)
        const resumed = send.mock.calls.slice(calls).flatMap(([, batch]) => batch)
        expect(resumed.length).toBeGreaterThan(0)
        expect(resumed.every(cmd => cmd.want === 0 && !cmd.activate)).toBe(true)
        expect(ping()).not.toBeNull()
        view.rerender(<FlagScreen {...props} cut/>)
        expect(ping()).toBeNull()
        expect(channels[0].close).toHaveBeenCalledOnce()
    })

    it("uses idle probes during the countdown and stops them at the result", async () => {
        const view = render(<FlagScreen {...props} match={{...match, time: -2}}/>)
        await advance(32)
        await advance(600)
        expect(send).toHaveBeenCalledWith(match.matchId, [])
        expect(commands()).toEqual([])
        expect(ping()).not.toBeNull()
        expect(document.querySelector(".countdown-start")).not.toBeNull()
        const joined = {...match, time: match.rules.roundSeconds - 2.8}
        view.rerender(<FlagScreen {...props} match={joined}/>)
        await advance(150)
        expect(screen.getByRole("timer", {name: "0:03"}).dataset.critical).toBe("true")
        view.rerender(<FlagScreen {...props} over={{matchId: match.matchId, standings: []}}/>)
        expect(ping()).toBeNull()
        expect(document.querySelector(".countdown-time-edge")).toBeNull()
        const calls = send.mock.calls.length
        await advance(2000)
        expect(send).toHaveBeenCalledTimes(calls)
    })

    it.each(["solo", "spectator"])("never claims a tab or probes the server for %s", async mode => {
        const solo = {
            setup: {teams: match.teams, teamOf: [0, 1], rules: FLAG_RULES}, name: "Test",
            load: async () => provinceOfGrid(match.grid, () => 0),
        }
        render(mode === "solo" ? <FlagScreen solo={solo} onDone={vi.fn()}/>
            : <FlagScreen {...props} match={{...match, watching: true}}/>)
        await advance(50)
        await advance(1600)
        expect(screen.getByRole("timer")).toBeTruthy()
        expect(send).not.toHaveBeenCalled()
        expect(channels).toHaveLength(0)
        expect(ping()).toBeNull()
    })
})
