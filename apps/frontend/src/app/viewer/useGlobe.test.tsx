// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, waitFor} from "@testing-library/react"
import {createRef, useRef} from "react"
import {useGlobe} from "./useGlobe.ts"
import {useRefusedClicks} from "../clicks/refusedClicksStore.ts"
import {useBonus} from "../bonus/bonusStore.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {ALL_OFF, NO_CHARGES} from "../../domain/bonus.ts"
import type {Globe} from "./globe.ts"
import {Countries} from "../../domain/countries.ts"
import type {MapView, Rendering} from "@clickplanet/globe/domain/display.ts"
import type {OwnershipsGetter, TileClicker, UpdatesListener} from "../../backends/backend.ts"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"

const createGlobe = vi.hoisted(() => vi.fn())
vi.mock("./globe.ts", () => ({createGlobe}))

const FRANCE = Countries.get("fr")!
const JAPAN = Countries.get("jp")!

const BOARD = Promise.resolve({name: "earth-1"} as BoardAsset)

const backends = () => ({
    board: BOARD,
    tileClicker: {} as TileClicker,
    ownershipsGetter: {} as OwnershipsGetter,
    updatesListener: {} as UpdatesListener,
    onClickAccepted: vi.fn(),
})

function fakeGlobe(): Globe & {
    setCountry: ReturnType<typeof vi.fn>,
    setCrowd: ReturnType<typeof vi.fn>,
    setBattle: ReturnType<typeof vi.fn>,
    capture: ReturnType<typeof vi.fn>,
    graphics: ReturnType<typeof vi.fn>,
    dispose: ReturnType<typeof vi.fn>,
} {
    return {tilesCount: 257_948, tilesRead: Promise.resolve(), setCountry: vi.fn(), setBonusesAllowed: vi.fn(), setCrowd: vi.fn(), setBattle: vi.fn(), takeReward: vi.fn(), setArmed: vi.fn(), setVirusAimed: vi.fn(), setMineAimed: vi.fn(), setTrapAimed: vi.fn(), setRallyAimed: vi.fn(), setPinAimed: vi.fn(), setSwitch: vi.fn(), setClickHue: vi.fn(), setMapView: vi.fn(), setHalo: vi.fn(), territoryOf: vi.fn(), showTerritory: vi.fn(), flyToLastLoss: vi.fn(), flyToTile: vi.fn(), flyToVoid: vi.fn(), flyToPoint: vi.fn(), sleep: vi.fn(), cover: vi.fn(), ground: vi.fn(), setMissions: vi.fn(), setClashStage: vi.fn(), peekStake: vi.fn(), setClashPins: vi.fn(), playPayoff: vi.fn(), flyToMission: vi.fn(), capture: vi.fn(), previewFlag: vi.fn(), graphics: vi.fn(), dispose: vi.fn()}
}

function Harness(props: {country: typeof FRANCE, noBonuses?: boolean, backends: ReturnType<typeof backends>, onResult: (r: unknown) => void}) {
    const container = useRef<HTMLDivElement>(null)
    props.onResult(useGlobe({container, ...props.backends, country: props.country, noBonuses: props.noBonuses, battle: false, clickHue: undefined, mapView: "split", halo: "calm", missions: [], rendering: "sharp"}))
    return <div ref={container}/>
}

let latest: ReturnType<typeof useGlobe>

function renderHook(country = FRANCE, deps = backends()) {
    const view = render(<Harness country={country} backends={deps} onResult={r => {
        latest = r as ReturnType<typeof useGlobe>
    }}/>)
    return {
        ...view,
        rerenderWith: (next: typeof FRANCE, nextDeps = deps) =>
            view.rerender(<Harness country={next} backends={nextDeps} onResult={r => {
                latest = r as ReturnType<typeof useGlobe>
            }}/>),
    }
}

beforeEach(() => {
    createGlobe.mockReset()
    vi.spyOn(console, "error").mockImplementation(() => {})
})

afterEach(cleanup)

describe("useGlobe", () => {
    it("reports loading until the globe resolves", async () => {
        let resolve: (globe: Globe) => void = () => {}
        createGlobe.mockReturnValue(new Promise<Globe>(r => {resolve = r}))

        renderHook()
        expect(latest.status).toEqual({state: 'loading'})

        await act(async () => resolve(fakeGlobe()))
        expect(latest.status).toEqual({state: 'ready'})
        expect(latest.tilesCount).toBe(257_948)
    })

    it("reports how much of the tiles has been read once the globe is ready, then that they all are", async () => {
        createGlobe.mockReturnValue(Promise.resolve(fakeGlobe()))

        renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))
        const {onLoadProgress} = createGlobe.mock.calls[0][0]

        expect(latest.tilesLoading).toBe(0)
        await act(async () => onLoadProgress(0.25))
        expect(latest.tilesLoading).toBe(0.25)
        await act(async () => onLoadProgress(1))
        expect(latest.tilesLoading).toBeUndefined()
    })

    it("shows the loaded board with the map, not a sample later", async () => {
        let resolve: (globe: Globe) => void = () => {}
        createGlobe.mockReturnValue(new Promise<Globe>(r => {resolve = r}))

        renderHook()
        const entries = [{country: FRANCE, tiles: 12}]
        createGlobe.mock.calls[0][0].onLeaderboardChange(entries, false)

        await act(async () => resolve(fakeGlobe()))
        expect(latest.status.state).toBe('ready')
        expect(latest.leaderboard).toEqual(entries)
    })

    it("reports the failure when the globe cannot be built", async () => {
        createGlobe.mockRejectedValue(new Error("WebGL unavailable"))

        renderHook()
        await waitFor(() => expect(latest.status).toEqual({state: 'failed'}))
    })

    it("hands the globe the listener for the clicks the server accepts", async () => {
        createGlobe.mockReturnValue(new Promise<Globe>(() => {}))
        const deps = backends()

        renderHook(FRANCE, deps)
        createGlobe.mock.calls[0][0].onClickAccepted({country: "fr", took: true})

        expect(deps.onClickAccepted).toHaveBeenCalledWith({country: "fr", took: true})
    })

    it("only offers the Void while the live map reports it", async () => {
        const globe = fakeGlobe()
        createGlobe.mockResolvedValue(globe)
        renderHook()
        await waitFor(() => expect(latest.status).toEqual({state: "ready"}))
        const change = createGlobe.mock.calls[0][0].onVoidChange
        expect(latest.worldVoid).toBeUndefined()
        const status = {area: 107, hearts: 3, paused: false, remainingBeats: 4}
        act(() => change(status))
        expect(latest.worldVoid).toEqual(status)
        latest.flyToVoid()
        expect(globe.flyToVoid).toHaveBeenCalledOnce()
        act(() => change())
        expect(latest.worldVoid).toBeUndefined()
    })

    it("builds the globe with the country selected at mount", async () => {
        createGlobe.mockResolvedValue(fakeGlobe())

        renderHook(JAPAN)
        await waitFor(() => expect(latest.status.state).toBe('ready'))
        expect(createGlobe.mock.calls[0][0]).toMatchObject({country: JAPAN})
    })

    it("does not rebuild the globe when the component re-renders", async () => {
        const globe = fakeGlobe()
        createGlobe.mockResolvedValue(globe)

        const {rerenderWith} = renderHook(FRANCE)
        await waitFor(() => expect(latest.status.state).toBe('ready'))

        rerenderWith(FRANCE)
        rerenderWith(FRANCE)

        expect(createGlobe).toHaveBeenCalledTimes(1)
        expect(globe.dispose).not.toHaveBeenCalled()
    })

    it("pushes a country change into the running globe instead of rebuilding it", async () => {
        const globe = fakeGlobe()
        createGlobe.mockResolvedValue(globe)

        const {rerenderWith} = renderHook(FRANCE)
        await waitFor(() => expect(latest.status.state).toBe('ready'))

        await act(async () => {rerenderWith(JAPAN)})

        expect(globe.setCountry).toHaveBeenCalledWith(JAPAN)
        expect(createGlobe).toHaveBeenCalledTimes(1)
        expect(globe.dispose).not.toHaveBeenCalled()
    })

    it("gives the running globe the player's hue, and every change of it", async () => {
        const globe = fakeGlobe()
        createGlobe.mockResolvedValue(globe)
        const deps = backends()

        function Hued(props: {hue: number | undefined}) {
            const container = useRef<HTMLDivElement>(null)
            useGlobe({container, ...deps, country: FRANCE, battle: false, clickHue: props.hue, mapView: "split", halo: "calm", missions: [], rendering: "sharp"})
            return <div ref={container}/>
        }

        const view = render(<Hued hue={270}/>)
        await waitFor(() => expect(globe.setClickHue).toHaveBeenCalledWith(270))

        await act(async () => {view.rerender(<Hued hue={undefined}/>)})

        expect(globe.setClickHue).toHaveBeenLastCalledWith(undefined)
        expect(createGlobe).toHaveBeenCalledTimes(1)
    })

    it("tells the running globe how many play, and every change of it, without a rebuild", async () => {
        const globe = fakeGlobe()
        createGlobe.mockResolvedValue(globe)
        const deps = backends()

        function Crowded(props: {crowd: number | undefined}) {
            const container = useRef<HTMLDivElement>(null)
            useGlobe({container, ...deps, country: FRANCE, crowd: props.crowd, battle: false, clickHue: undefined, mapView: "split", halo: "calm", missions: [], rendering: "sharp"})
            return <div ref={container}/>
        }

        const view = render(<Crowded crowd={undefined}/>)
        await waitFor(() => expect(globe.setCrowd).toHaveBeenCalledWith(undefined))

        await act(async () => {view.rerender(<Crowded crowd={4}/>)})

        expect(globe.setCrowd).toHaveBeenLastCalledWith(4)
        expect(createGlobe).toHaveBeenCalledTimes(1)
    })

    it("tells the running globe a battle runs, and when it ends, without a rebuild", async () => {
        const globe = fakeGlobe()
        createGlobe.mockResolvedValue(globe)
        const deps = backends()

        function Battling(props: {battle: boolean}) {
            const container = useRef<HTMLDivElement>(null)
            useGlobe({container, ...deps, country: FRANCE, battle: props.battle, clickHue: undefined, mapView: "split", halo: "calm", missions: [], rendering: "sharp"})
            return <div ref={container}/>
        }

        const view = render(<Battling battle={true}/>)
        await waitFor(() => expect(globe.setBattle).toHaveBeenCalledWith(true))

        await act(async () => {view.rerender(<Battling battle={false}/>)})

        expect(globe.setBattle).toHaveBeenLastCalledWith(false)
        expect(createGlobe).toHaveBeenCalledTimes(1)
    })

    it("builds the globe in the chosen map view, and pushes every change of it", async () => {
        const globe = fakeGlobe()
        createGlobe.mockResolvedValue(globe)
        const deps = backends()

        function Viewed(props: {view: MapView}) {
            const container = useRef<HTMLDivElement>(null)
            useGlobe({container, ...deps, country: FRANCE, battle: false, clickHue: undefined, mapView: props.view, halo: "calm", missions: [], rendering: "sharp"})
            return <div ref={container}/>
        }

        const view = render(<Viewed view="tiles"/>)
        await waitFor(() => expect(globe.setMapView).toHaveBeenCalledWith("tiles"))
        expect(createGlobe.mock.calls[0][0].mapView).toBe("tiles")

        await act(async () => {view.rerender(<Viewed view="split"/>)})

        expect(globe.setMapView).toHaveBeenLastCalledWith("split")
        expect(createGlobe).toHaveBeenCalledTimes(1)
    })

    it("builds the globe with the provinces coming in by the zoom: the play page has no setting for them", async () => {
        const globe = fakeGlobe()
        createGlobe.mockResolvedValue(globe)
        const deps = backends()

        function Played() {
            const container = useRef<HTMLDivElement>(null)
            useGlobe({container, ...deps, country: FRANCE, battle: false, clickHue: undefined, mapView: "split", halo: "calm", missions: [], rendering: "sharp"})
            return <div ref={container}/>
        }

        render(<Played/>)
        await waitFor(() => expect(createGlobe).toHaveBeenCalledTimes(1))
        expect(createGlobe.mock.calls[0][0].provinces).toBe(true)
    })

    it("rebuilds the globe in the new rendering when it changes, and only then", async () => {
        createGlobe.mockImplementation(async () => fakeGlobe())
        const deps = backends()

        function Rendered(props: {rendering: Rendering}) {
            const container = useRef<HTMLDivElement>(null)
            useGlobe({container, ...deps, country: FRANCE, battle: false, clickHue: undefined, mapView: "split", halo: "calm", missions: [], rendering: props.rendering})
            return <div ref={container}/>
        }

        const view = render(<Rendered rendering="sharp"/>)
        await waitFor(() => expect(createGlobe).toHaveBeenCalledTimes(1))
        await act(async () => {view.rerender(<Rendered rendering="sharp"/>)})
        expect(createGlobe).toHaveBeenCalledTimes(1)

        await act(async () => {view.rerender(<Rendered rendering="soft"/>)})

        expect(createGlobe).toHaveBeenCalledTimes(2)
        expect(createGlobe.mock.calls[0][0].rendering).toBe("sharp")
        expect(createGlobe.mock.calls[1][0].rendering).toBe("soft")
    })

    it("rebuilds the globe when a backend is swapped", async () => {
        const globe = fakeGlobe()
        createGlobe.mockResolvedValue(globe)

        const {rerenderWith} = renderHook(FRANCE)
        await waitFor(() => expect(latest.status.state).toBe('ready'))

        await act(async () => {rerenderWith(FRANCE, backends())})

        expect(createGlobe).toHaveBeenCalledTimes(2)
        expect(globe.dispose).toHaveBeenCalledTimes(1)
    })

    it("covers the running globe, and a globe built under the cover starts covered", async () => {
        const first = fakeGlobe()
        createGlobe.mockResolvedValueOnce(first)

        const {rerenderWith} = renderHook(FRANCE)
        await waitFor(() => expect(latest.status.state).toBe('ready'))
        act(() => latest.cover(true))
        expect(first.cover).toHaveBeenLastCalledWith(true)

        const second = fakeGlobe()
        createGlobe.mockResolvedValueOnce(second)
        await act(async () => {rerenderWith(FRANCE, backends())})
        await waitFor(() => expect(second.cover).toHaveBeenLastCalledWith(true))

        act(() => latest.cover(false))
        expect(second.cover).toHaveBeenLastCalledWith(false)
    })

    it("disposes the globe on unmount", async () => {
        const globe = fakeGlobe()
        createGlobe.mockResolvedValue(globe)

        const {unmount} = renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))

        unmount()
        expect(globe.dispose).toHaveBeenCalledTimes(1)
    })

    it("disposes a globe that resolves after the component is gone", async () => {
        const globe = fakeGlobe()
        let resolve: (globe: Globe) => void = () => {}
        createGlobe.mockReturnValue(new Promise<Globe>(r => {resolve = r}))

        const {unmount} = renderHook()
        unmount()

        await act(async () => resolve(globe))
        expect(globe.dispose).toHaveBeenCalledTimes(1)
    })

    it("aborts the load when the component goes away first", async () => {
        createGlobe.mockReturnValue(new Promise(() => {}))

        const {unmount} = renderHook()
        const {signal} = createGlobe.mock.calls[0][0]
        expect(signal.aborted).toBe(false)

        unmount()
        expect(signal.aborted).toBe(true)
    })

    it("publishes leaderboard updates on the next sample", async () => {
        createGlobe.mockResolvedValue(fakeGlobe())

        renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))

        const entries = [{country: FRANCE, tiles: 12}]
        await act(async () => createGlobe.mock.calls[0][0].onLeaderboardChange(entries, true))
        await waitFor(() => expect(latest.leaderboard).toEqual(entries))
    })

    it("badges what lands live, and not the map the globe starts from", async () => {
        createGlobe.mockResolvedValue(fakeGlobe())

        renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))

        const change = createGlobe.mock.calls[0][0].onLeaderboardChange

        await act(async () => change([{country: FRANCE, tiles: 12}], false))
        await waitFor(() => expect(latest.leaderboard).toHaveLength(1))
        expect(latest.tileDeltas.size).toBe(0)

        await act(async () => change([{country: FRANCE, tiles: 14}], true))
        await waitFor(() => expect(latest.tileDeltas.get("fr")?.net).toBe(2))
    })

    it("hands a capture to the globe that is running", async () => {
        const globe = fakeGlobe()
        const frame = {pixels: new Uint8ClampedArray(4), width: 1, height: 1}
        globe.capture.mockResolvedValue(frame)
        createGlobe.mockResolvedValue(globe)

        renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))

        await expect(latest.capture()).resolves.toBe(frame)
    })

    it("refuses a capture before there is a globe, rather than waiting forever", async () => {
        createGlobe.mockReturnValue(new Promise(() => {}))

        renderHook()

        await expect(latest.capture()).rejects.toThrow()
    })

    it("asks the globe that is running what WebGL says of the card", async () => {
        const globe = fakeGlobe()
        const card = {vendor: "Apple Inc.", renderer: "Apple GPU", version: "WebGL 2.0", maxTextureSize: 4096, contextLost: false}
        globe.graphics.mockReturnValue(card)
        createGlobe.mockResolvedValue(globe)

        renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))

        expect(latest.graphics()).toBe(card)
    })

    it("says nothing of the card before there is a globe", () => {
        createGlobe.mockReturnValue(new Promise(() => {}))

        renderHook()

        expect(latest.graphics()).toEqual({vendor: "", renderer: "", version: "", maxTextureSize: 0, contextLost: false})
    })

    it("does nothing until the container element exists", () => {
        createGlobe.mockResolvedValue(fakeGlobe())

        function NoContainer() {
            useGlobe({container: createRef<HTMLDivElement>(), ...backends(), country: FRANCE, battle: false, clickHue: undefined, mapView: "split", halo: "calm", missions: [], rendering: "sharp"})
            return null
        }
        render(<NoContainer/>)

        expect(createGlobe).not.toHaveBeenCalled()
    })
})

describe("useGlobe refused clicks", () => {
    beforeEach(() => createGlobe.mockResolvedValue(fakeGlobe()))
    afterEach(() => useRefusedClicks.setState(useRefusedClicks.getInitialState(), true))

    it("counts every click the bank or a frozen map refused, so each one can be shown", async () => {
        renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))
        const {onRateLimited, onFrozen} = createGlobe.mock.calls[0][0]

        act(() => {
            onRateLimited()
            onFrozen()
            onRateLimited()
        })

        expect(useRefusedClicks.getState().refusals).toBe(3)
    })

    it("raises the VPN flag apart from that count", async () => {
        renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))

        act(() => createGlobe.mock.calls[0][0].onVPNBlocked())

        expect(useRefusedClicks.getState()).toMatchObject({vpnBlocked: true, refusals: 0})
    })

    it("leaves nothing to show once it is gone", async () => {
        const {unmount} = renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))
        act(() => createGlobe.mock.calls[0][0].onBanned(Date.now() + 3600_000))

        unmount()

        expect(useRefusedClicks.getState().bannedUntil).toBeUndefined()
    })
})

describe("useGlobe bonus state", () => {
    afterEach(() => useBonus.setState(useBonus.getInitialState(), true))

    it("applies a flag's bonus policy to the running globe and restores it on exit", async () => {
        const globe = fakeGlobe()
        createGlobe.mockResolvedValue(globe)
        const deps = backends()
        const flag = (disabled: boolean) => <Harness country={FRANCE} noBonuses={disabled} backends={deps} onResult={() => {}}/>
        const {rerender} = render(flag(false))
        await waitFor(() => expect(globe.setBonusesAllowed).toHaveBeenLastCalledWith(true))
        rerender(flag(true))
        expect(globe.setBonusesAllowed).toHaveBeenLastCalledWith(false)
        rerender(flag(false))
        expect(globe.setBonusesAllowed).toHaveBeenLastCalledWith(true)
        expect(createGlobe).toHaveBeenCalledOnce()
    })

    it("puts the charges, the rules, the switches and the armed bomb the globe tells in the bonus store", async () => {
        createGlobe.mockReturnValue(Promise.resolve(fakeGlobe()))
        renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))
        const {onCharges, onRules, onSwitchesChange, onArmedChange} = createGlobe.mock.calls[0][0]
        const charges = {...NO_CHARGES, shields: 3}
        const rules = {blastRadius: 0.03, enclosureMaxTiles: 25, spreadClicks: 8, enclosures: 3, shields: 12, tileShields: 10, toll: [], signInRefill: false, enclosuresUnlimited: false}

        act(() => {
            onCharges(charges)
            onRules(rules)
            onSwitchesChange({...ALL_OFF, shield: true})
            onArmedChange(true)
        })

        expect(useBonus.getState()).toMatchObject({charges, rules, switches: {...ALL_OFF, shield: true}, bombArmed: true})
    })

    it("asks the globe for the other state of the bomb and of a switch than the store holds", async () => {
        const globe = fakeGlobe()
        createGlobe.mockReturnValue(Promise.resolve(globe))
        renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))

        latest.toggleBomb()
        latest.toggleSwitch("spread")
        act(() => useBonus.setState({bombArmed: true, switches: {...ALL_OFF, spread: true}}))
        latest.toggleBomb()
        latest.toggleSwitch("spread")

        expect(vi.mocked(globe.setArmed).mock.calls).toEqual([[true], [false]])
        expect(vi.mocked(globe.setSwitch).mock.calls).toEqual([["spread", true], ["spread", false]])
    })

    it("aims the flag form's pin when the form asks, and gives the form the pin the globe puts or its put away", async () => {
        const globe = fakeGlobe()
        createGlobe.mockReturnValue(Promise.resolve(globe))
        renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))
        const {onPinned, onPinAimChange} = createGlobe.mock.calls[0][0]
        useFlagForm.getState().compose({name: "Bavaria"})

        act(() => useFlagForm.getState().aim())
        expect(vi.mocked(globe.setPinAimed).mock.calls.at(-1)).toEqual([true])

        act(() => onPinned({pin: {latitude: 48.1, longitude: 11.6}, place: "Upper Bavaria"}))
        expect(useFlagForm.getState()).toMatchObject({aiming: false, draft: {name: "Bavaria", pinned: {pin: {latitude: 48.1, longitude: 11.6}, place: "Upper Bavaria"}}})
        expect(vi.mocked(globe.setPinAimed).mock.calls.at(-1)).toEqual([false])

        act(() => useFlagForm.getState().aim())
        act(() => onPinAimChange(false))
        expect(useFlagForm.getState().aiming).toBe(false)
        useFlagForm.setState(useFlagForm.getInitialState(), true)
    })

    it("leaves nothing held once it is gone", async () => {
        createGlobe.mockReturnValue(Promise.resolve(fakeGlobe()))
        const {unmount} = renderHook()
        await waitFor(() => expect(latest.status.state).toBe('ready'))
        act(() => createGlobe.mock.calls[0][0].onCharges({...NO_CHARGES, bombs: 1}))

        unmount()

        expect(useBonus.getState().charges).toEqual(NO_CHARGES)
    })
})
