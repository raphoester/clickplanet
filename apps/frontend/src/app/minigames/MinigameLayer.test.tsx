// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, screen} from "@testing-library/react"
import {FLAG_RULES} from "../../backends/flag.ts"
import type {FlagMatch, LoopMatch, MinigamesBackend, PlaneMatch, Practice} from "../../backends/minigames.ts"
import {useMinigames} from "./minigamesStore.ts"
import {useClashes} from "../clashes/clashesStore.ts"
import {netStats} from "./netStats.ts"
import MinigameLayer from "./MinigameLayer.tsx"

vi.mock("./plane/PlaneScreen.tsx", () => ({default: ({match, onDone}: {match: PlaneMatch, onDone: () => void}) => <button data-testid="plane" onClick={onDone}>{match.matchId}</button>}))
vi.mock("./flag/FlagScreen.tsx", () => ({default: ({match}: {match: FlagMatch}) => <div data-testid="flag">{match.matchId}</div>}))
vi.mock("./loop/LoopLive.tsx", () => ({default: ({match}: {match: LoopMatch}) => <div data-testid="loop">{match.matchId}</div>}))

const grid = {centre: {x: 0, y: 0, z: 1}, unit: 0.001, cols: 1, rows: 1, x0: 0, y0: 0, cells: [0]}

const plane: PlaneMatch = {
    game: "plane", matchId: "p1", board: "earth-2", provinceId: 173, grid, teams: ["fr", "de"],
    pilots: [{accountId: "a", team: 0}, {accountId: "b", team: 1}], plane: 0,
    rules: {speed: 12, turnRate: 4.4, bombRadius: 4, bombs: 4, reload: 2, roundSeconds: 120, loopRecharge: 5, knockout: 6},
    owners: [1], forts: [], pads: [], time: -2, heard: 0, watching: false,
}

const loop: LoopMatch = {
    game: "loop", matchId: "l1", board: "earth-2", provinceId: 173, grid, teams: ["fr", "de"],
    pilots: [{accountId: "a", team: 0}, {accountId: "b", team: 1}], pilot: 0,
    rules: {speed: 10.5, turnPerSpeed: 2.33, roundSeconds: 120, respawnSeconds: 2, selfGrace: 3},
    owners: [1], homes: [], trails: [[], []], time: -2, heard: 0, watching: false,
}

const room = (game: Practice["game"], seated: boolean): Practice => ({game, open: true, seated, seats: []})

const backend: MinigamesBackend = {
    follow: () => () => undefined,
    watch: () => () => undefined,
    joinPractice: () => Promise.resolve(),
    leavePractice: () => Promise.resolve(),
    sendInputs: () => Promise.resolve(),
    sendLoopInputs: () => Promise.resolve(),
    sendFlagInputs: () => Promise.resolve(),
    reportMatchStats: vi.fn(async () => {}),
}

function layer(props: {sleep?: (on: boolean) => void, practice?: boolean, loopRoom?: boolean, flagRoom?: boolean} = {}) {
    return render(<MinigameLayer backend={Promise.resolve(backend)} board={new Promise(() => undefined)} country="fr"
                                 flyToPoint={() => 0} sleep={() => undefined} {...props}/>)
}

describe("the minigame layer", () => {
    beforeEach(() => vi.useFakeTimers())

    afterEach(() => {
        cleanup()
        useMinigames.getState().close()
        useMinigames.setState(useMinigames.getInitialState(), true)
        useClashes.setState({mine: undefined})
        vi.clearAllMocks()
        vi.useRealTimers()
    })

    it("reports once on match over, across reconnects and a rejected call", async () => {
        useClashes.setState({mine: plane.matchId})
        vi.mocked(backend.reportMatchStats).mockRejectedValueOnce(new Error("offline"))
        const view = layer({practice: false})
        const {take} = useMinigames.getState()
        await act(async () => take({kind: "match", match: plane}))
        expect(document.querySelector(".net-panel")).toBeNull()
        document.dispatchEvent(Object.assign(new Event("pointerdown"), {pointerType: "touch"}))
        netStats.corrected(0.1)
        await act(async () => take({kind: "match", match: {...plane, time: 12}}))
        expect(backend.reportMatchStats).not.toHaveBeenCalled()
        netStats.corrected(0.4)
        await act(async () => take({kind: "over", over: {matchId: plane.matchId, standings: []}}))
        expect(backend.reportMatchStats).toHaveBeenCalledWith(expect.objectContaining({matchId: plane.matchId, corrections: 2, touch: true}))
        view.unmount()
        expect(backend.reportMatchStats).toHaveBeenCalledTimes(1)
        expect(netStats.measuring).toBe(false)
    })

    it("submits on early exit without waiting for a response or the fade", async () => {
        useClashes.setState({mine: plane.matchId})
        vi.mocked(backend.reportMatchStats).mockReturnValueOnce(new Promise(() => {}))
        layer({practice: false})
        await act(async () => useMinigames.getState().take({kind: "match", match: plane}))
        await act(async () => vi.advanceTimersByTime(400))
        act(() => screen.getByTestId("plane").click())
        expect(backend.reportMatchStats).toHaveBeenCalledTimes(1)
        await act(async () => vi.advanceTimersByTime(500))
        expect(screen.queryByTestId("plane")).toBeNull()
        expect(backend.reportMatchStats).toHaveBeenCalledTimes(1)
    })

    it("reports when a live clash unmounts and skips practice and watching", async () => {
        const view = layer()
        const {take} = useMinigames.getState()
        await act(async () => take({kind: "match", match: plane}))
        expect(netStats.measuring).toBe(false)
        await act(async () => {
            useClashes.setState({mine: loop.matchId})
            take({kind: "match", match: {...loop, watching: true}})
        })
        expect(netStats.measuring).toBe(false)
        await act(async () => take({kind: "match", match: loop}))
        expect(backend.reportMatchStats).not.toHaveBeenCalled()
        view.unmount()
        expect(backend.reportMatchStats).toHaveBeenCalledWith(expect.objectContaining({matchId: loop.matchId}))
    })

    it("sleeps only after landing and wakes even if the match is unmounted", async () => {
        const sleep = vi.fn()
        const view = layer({sleep})
        await act(async () => useMinigames.getState().take({kind: "match", match: loop}))
        expect(sleep).not.toHaveBeenCalled()
        await act(async () => vi.advanceTimersByTime(400))
        expect(sleep.mock.calls).toEqual([[true]])
        view.unmount()
        expect(sleep.mock.calls).toEqual([[true], [false]])
    })

    it("does not dismiss a new match that starts during the previous exit", async () => {
        layer()
        await act(async () => useMinigames.getState().take({kind: "match", match: plane}))
        await act(async () => vi.advanceTimersByTime(400))
        act(() => screen.getByTestId("plane").click())
        await act(async () => useMinigames.getState().take({kind: "match", match: loop}))
        await act(async () => vi.advanceTimersByTime(500))
        expect(screen.getByTestId("loop").textContent).toBe("l1")
    })

    it("opens the loop's screen on a loop match and the plane's on a plane match", async () => {
        layer()
        await act(async () => useMinigames.getState().take({kind: "match", match: loop}))
        await act(async () => vi.advanceTimersByTime(400))
        expect(screen.getByTestId("loop").textContent).toBe("l1")
        expect(screen.queryByTestId("plane")).toBeNull()

        await act(async () => useMinigames.getState().close())
        await act(async () => useMinigames.getState().take({kind: "match", match: plane}))
        await act(async () => vi.advanceTimersByTime(400))
        expect(screen.getByTestId("plane").textContent).toBe("p1")
        expect(screen.queryByTestId("loop")).toBeNull()
    })

    it("loads Flag Chase for a booking even with every practice switch off", async () => {
        layer({practice: false})
        const match: FlagMatch = {
            game: "flag", matchId: "f1", board: loop.board, provinceId: loop.provinceId, grid,
            teams: loop.teams, pilots: loop.pilots, pilot: 0, rules: FLAG_RULES, trail: [], time: -2, heard: 0, watching: false,
            state: {carrier: -1, hook: {x: 0, y: 0}, pilots: [], safeUntil: 0, streak: 0, halfWidth: 0.95, scores: [], trailCount: 0},
        }
        await act(async () => useMinigames.getState().take({kind: "match", match}))
        await act(async () => vi.advanceTimersByTime(400))
        expect(screen.getByTestId("flag").textContent).toBe("f1")
        expect(screen.queryByTestId("loop")).toBeNull()
        expect(screen.queryByTestId("plane")).toBeNull()
    })

    it("keeps the online Flag Chase room independent of the other games", async () => {
        layer({practice: false, flagRoom: true})
        await act(async () => {
            useMinigames.getState().take({kind: "practice", practice: room("loop", true)})
            useMinigames.getState().take({kind: "practice", practice: room("flag", false)})
        })
        expect(screen.getByText("Flag Chase online")).toBeTruthy()
        expect(screen.queryByText("Waiting for a rival…")).toBeNull()
        await act(async () => useMinigames.getState().take({kind: "practice", practice: room("flag", true)}))
        expect(screen.getByText("Waiting for a rival…")).toBeTruthy()
    })

    it("shows each room's own state: the loop room seated leaves the plane room's button free", async () => {
        layer({practice: true, loopRoom: true})
        await act(async () => {
            useMinigames.getState().take({kind: "practice", practice: room("loop", true)})
            useMinigames.getState().take({kind: "practice", practice: room("plane", false)})
        })

        expect(screen.getByText("Plane battle")).toBeTruthy()
        expect(screen.queryByText("Loop battle online")).toBeNull()
        expect(screen.getAllByText("Waiting for a rival…")).toHaveLength(1)
    })

    it("hides the loop room's entry without the loop test flag", async () => {
        layer({practice: true})
        await act(async () => useMinigames.getState().take({kind: "practice", practice: room("loop", true)}))

        expect(screen.getByText("Plane battle")).toBeTruthy()
        expect(screen.queryByText("Waiting for a rival…")).toBeNull()
    })
})
