// @vitest-environment jsdom
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import type {MinigamesBackend, PlaneMatch} from "../../../backends/minigames.ts"
import {useSoundSettings} from "../../sound/soundSettingsStore.ts"
import * as draw from "./draw.ts"
import {NetPlay} from "./play.ts"
import {Game} from "./run.ts"
import {sound} from "./sound.ts"
import PlaneScreen from "./PlaneScreen.tsx"

// Keep the real game loop, network clock and HUD. No WebGL or remote assets.
vi.mock("@clickplanet/globe/terrain.ts", () => ({loadTerrain: async () => [0], terrainColours: () => []}))
vi.mock("@clickplanet/globe/domain/latticeCells.ts", () => ({cellOf: () => 0, latticeFaces: vi.fn()}))
vi.mock("./stage.ts", () => ({
    PLANE_SPAN: 1,
    Stage: vi.fn(() => ({
        colours: [1, 2].map(() => ({getHexString: () => "000000"})),
        colourCss: () => "blue",
        setAltitude: vi.fn(), setRound: vi.fn(), update: vi.fn(), dispose: vi.fn(),
    })),
}))
vi.mock("./field.ts", () => ({
    Field: vi.fn(() => ({
        setFlat: vi.fn(), setMap: vi.fn(), setOwners: vi.fn(), setFlagFrames: vi.fn(),
        frame: vi.fn(), project: vi.fn(), render: vi.fn(), dispose: vi.fn(),
    })),
}))

const match: PlaneMatch = {
    game: "plane", matchId: "test", board: "earth-2", provinceId: 1, watching: true, plane: 0, heard: 0, time: 50.2,
    grid: {centre: {x: 0, y: 0, z: 1}, unit: 0.001, cells: [0, 1, 2, 3], x0: 0, y0: 0, cols: 2, rows: 2},
    teams: ["fr", "it"], pilots: [{team: 0, accountId: "a"}, {team: 1, accountId: "b"}],
    rules: {speed: 12, turnRate: 4.4, bombRadius: 4, bombs: 4, reload: 1.5, roundSeconds: 60, loopRecharge: 5, knockout: 6},
    owners: [1, 1, 1, 2], forts: [], pads: [],
}
const board = Promise.resolve({name: match.board, urls: {terrain: ""}, lattice: {cols: 1}} as BoardAsset)
const props = {match, board, backend: {} as MinigamesBackend, over: undefined, onDone: vi.fn()}
const over = {matchId: match.matchId, standings: match.teams.map((country, i) => ({country, tiles: 3 - i * 2, kills: 0, deaths: 0}))}
const advance = () => act(async () => { await vi.advanceTimersByTimeAsync(120) })
const original = useSoundSettings.getState().settings

describe("Dogfight countdown", () => {
    beforeEach(() => {
        vi.useFakeTimers({toFake: ["performance", "requestAnimationFrame", "cancelAnimationFrame", "setTimeout", "clearTimeout"]})
        vi.stubGlobal("ImageData", class {data = new Uint8ClampedArray(16)})
        vi.spyOn(draw, "loadAtlas").mockResolvedValue(new Image())
        vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(new Proxy({}, {get: () => () => undefined}) as CanvasRenderingContext2D)
        useSoundSettings.getState().setSettings({...original, enabled: true})
    })

    afterEach(() => {
        cleanup()
        useSoundSettings.getState().setSettings(original)
        vi.restoreAllMocks()
        vi.unstubAllGlobals()
        vi.useRealTimers()
    })

    it("uses the join time until the server clock is ready, including after a reconnect", async () => {
        const now = vi.spyOn(NetPlay.prototype, "serverNow").mockReturnValue(NaN)
        const play = vi.spyOn(sound, "play")
        const {rerender} = render(<PlaneScreen {...props}/>)
        expect(screen.getByRole("status")).toBeTruthy()
        await advance()
        expect(screen.getByRole("timer").textContent).toBe("10")
        expect(play).not.toHaveBeenCalled()
        now.mockReturnValue(50.9)
        await advance()
        now.mockReturnValue(51)
        await advance()
        expect(screen.getByRole("timer").textContent).toBe("9")
        expect(play).toHaveBeenCalledWith("clock", expect.any(Object))
        now.mockReturnValue(NaN)
        const joined = {...match, time: 59.9}
        rerender(<PlaneScreen {...props} match={joined}/>)
        await advance()
        expect(screen.getByRole("timer", {name: "0:01"}).dataset.critical).toBe("true")
        fireEvent.click(screen.getByRole("button", {name: "Follow Italy"}))
        await advance()
        expect(screen.getByRole("timer").textContent).toBe("1")
        rerender(<PlaneScreen {...props} match={joined} over={over}/>)
        expect(screen.queryByRole("timer")).toBeNull()
        expect(document.querySelector(".countdown-time-edge")).toBeNull()
        expect(play).toHaveBeenCalledOnce()
    })

    it("clears the gold start count and the clock on an interrupted match", async () => {
        const starting = {...match, time: -2.5}
        const {rerender} = render(<PlaneScreen {...props} match={starting}/>)
        await advance()
        expect(document.querySelector(".countdown-start")?.textContent).toBe("3")
        expect(screen.getByRole("timer").textContent).toBe("1:00")
        rerender(<PlaneScreen {...props} match={starting} cut/>)
        expect(screen.queryByRole("timer")).toBeNull()
        expect(document.querySelector(".countdown-start")).toBeNull()
    })

    it("keeps the first thumb steering during a second tap and plays the pilot's result once", async () => {
        vi.stubGlobal("BroadcastChannel", undefined)
        const play = vi.spyOn(sound, "play")
        const bomb = vi.spyOn(Game.prototype, "bomb").mockImplementation(() => undefined)
        const flying = {...match, watching: false}
        const {rerender} = render(<PlaneScreen {...props} match={flying}/>)
        await advance()
        const surface = document.querySelector(".plane-overlay")!
        const stick = document.querySelector<HTMLElement>(".match-stick")!
        expect(fireEvent.keyDown(screen.getByRole("button", {name: "Sound off"}), {key: " "})).toBe(true)
        expect(bomb).not.toHaveBeenCalled()
        fireEvent.pointerDown(surface, {pointerId: 1, clientX: 100, clientY: 100})
        fireEvent.pointerMove(surface, {pointerId: 1, clientX: 150, clientY: 100})
        expect(stick.hidden).toBe(false)
        expect(stick.style.getPropertyValue("--dx")).toBe("14px")
        fireEvent.pointerDown(surface, {pointerId: 2})
        fireEvent.pointerUp(surface, {pointerId: 2})
        expect(bomb).toHaveBeenCalledOnce()
        expect(stick.hidden).toBe(false)
        fireEvent.pointerCancel(window, {pointerId: 1})
        expect(stick.hidden).toBe(true)
        rerender(<PlaneScreen {...props} match={flying} over={over}/>)
        await advance()
        expect(play.mock.calls).toEqual([["victory"]])
        expect(screen.getByRole("dialog", {name: "Victory"})).toBeTruthy()
    })
})
