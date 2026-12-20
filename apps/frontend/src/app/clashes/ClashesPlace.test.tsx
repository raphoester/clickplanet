// @vitest-environment jsdom
import {afterEach, beforeAll, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen, waitFor} from "@testing-library/react"
import {type ClashesBackend, type Clash, type ClashPlayer, type ClashRules, ClashRefused} from "../../backends/clashes.ts"
import {marked, NO_MARKS} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {Room} from "./ClashRoom.tsx"
import ClashesPlace from "./ClashesPlace.tsx"
import {flashKey, useClashes} from "./clashesStore.ts"
import {useClashDoor} from "./clashDoor.ts"
import {useScreen} from "../hud/screenStore.ts"
import type {BoardGround} from "../viewer/globe.ts"

vi.mock("./smallPlanet.ts", () => ({
    SmallPlanet: class {
        show() {}
        fit() {}
        dispose() {}
    },
}))

const player = (accountId: string, country: string, ready = true, count = 10): ClashPlayer =>
    ({accountId, country, bet: {epicentre: count ? 5 : 0, count}, ready, short: false, stake: []})

const clashOf = (players: ClashPlayer[]): Clash => ({
    id: "l-1", version: 4, organiser: "a-1", board: "earth-2", province: 173, centre: 5, teamSize: 2, game: "plane", phase: "open",
    players, openedAt: 1, kicked: [],
})

const noop = () => undefined

const BACKEND = {allowance: () => Promise.resolve({organised: 0, joined: 0, dayEndsAt: 0})} as unknown as ClashesBackend

afterEach(() => {
    cleanup()
    useClashes.setState(useClashes.getInitialState(), true)
    useGuides.setState({known: false, marks: NO_MARKS, unsent: []})
})

describe("the room", () => {
    it.each([0, 10])("starts a full simple clash with a %i tile buy-in and no manual setup", (buyIn) => {
        const players = [player("a-1", "fr", true, buyIn), player("a-2", "de", true, buyIn)]
        const clash = {...clashOf(players), teamSize: 1, buyIn}
        const onLock = vi.fn()
        render(<Room clash={clash} accountId="a-1" onReady={noop} onBet={noop} onChange={noop}
                     onLeave={noop} onKick={noop} onLock={onLock}/>)

        expect(screen.getByText(`Buy-in · ${buyIn} tiles`)).toBeTruthy()
        expect(screen.getAllByRole("img", {name: "Ready"})).toHaveLength(2)
        expect(screen.queryByRole("button", {name: /Ready|Change bet|Change rules|Check tiles/})).toBeNull()
        fireEvent.click(screen.getByRole("button", {name: "Start"}))
        expect(onLock).toHaveBeenCalledOnce()
    })

    it("lets only the short player recheck a fixed stake", () => {
        const players = [player("a-1", "fr"), {...player("a-2", "de", false), short: true}]
        const clash = {...clashOf(players), teamSize: 1, buyIn: 10}
        const onReady = vi.fn()
        const room = (id: string) => <Room clash={clash} accountId={id} onReady={onReady} onBet={noop}
                                          onLeave={noop} onKick={noop} onLock={noop}/>
        const {rerender} = render(room("a-1"))
        expect(screen.getByRole<HTMLButtonElement>("button", {name: "Start"}).disabled).toBe(true)
        expect(screen.queryByRole("button", {name: "Check tiles"})).toBeNull()
        rerender(room("a-2"))
        expect(screen.queryByRole("button", {name: /Change bet/})).toBeNull()
        fireEvent.click(screen.getByRole("button", {name: "Check tiles"}))
        expect(onReady).toHaveBeenCalledOnce()
    })

    it("lets the organiser start once every country is full and every player ready", () => {
        const four = [player("a-1", "fr"), player("a-2", "fr"), player("a-3", "de"), player("a-4", "de")]
        render(<Room clash={clashOf(four)} accountId="a-1" onReady={noop} onBet={noop} onLeave={noop} onKick={noop} onLock={noop}/>)

        expect((screen.getByRole("button", {name: "Start"}) as HTMLButtonElement).disabled).toBe(false)
        expect(screen.getAllByRole("button", {name: /^Kick/})).toHaveLength(3)
    })

    it("holds the start while a seat is empty or a player not ready, and shows the empty seat", () => {
        const three = [player("a-1", "fr"), player("a-2", "fr", false), player("a-3", "de")]
        render(<Room clash={clashOf(three)} accountId="a-1" onReady={noop} onBet={noop} onLeave={noop} onKick={noop} onLock={noop}/>)

        expect((screen.getByRole("button", {name: "Start"}) as HTMLButtonElement).disabled).toBe(true)
        expect(screen.getAllByText("Empty seat")).toHaveLength(1)
    })

    it("shows no start nor kick to a player who did not organise", () => {
        render(<Room clash={clashOf([player("a-1", "fr"), player("a-3", "de")])} accountId="a-3"
                     onReady={noop} onBet={noop} onLeave={noop} onKick={noop} onLock={noop}/>)

        expect(screen.queryByRole("button", {name: "Start"})).toBeNull()
        expect(screen.queryByRole("button", {name: /^Kick/})).toBeNull()
    })

    it("edits only the player's own bet and keeps the separate tile previews", () => {
        const clash = clashOf([player("a-1", "fr", false, 60), player("a-3", "de")])
        const onBet = vi.fn()
        const {rerender} = render(<Room clash={clash} accountId="a-1"
                                        onReady={noop} onBet={onBet} onLeave={noop} onKick={noop} onLock={noop}/>)

        const edits = screen.getAllByRole("button", {name: /Change bet/})
        expect(edits.map((button) => button.getAttribute("aria-label"))).toEqual(["Change bet (60 tiles)"])
        expect(screen.getAllByRole("button", {name: /^Show .+ tiles at stake$/})).toHaveLength(2)
        fireEvent.click(edits[0])
        expect(onBet).toHaveBeenCalledOnce()

        rerender(<Room clash={{...clash, phase: "locking"}} accountId="a-1"
                       onReady={noop} onBet={onBet} onLeave={noop} onKick={noop} onLock={noop}/>)
        expect(screen.queryByRole("button", {name: /Change bet/})).toBeNull()
    })

    it("flashes a bet that just changed, and marks a short bet with what its player holds", () => {
        vi.useFakeTimers({now: 10_000})
        try {
            const short = {...player("a-1", "fr", false, 30), short: true}
            useClashes.setState({
                flashes: {[flashKey("l-1", "a-3")]: 9_500},
                shorts: {[flashKey("l-1", "a-1")]: {count: 30, held: 12}},
            })
            const {container} = render(<Room clash={clashOf([short, player("a-3", "de")])} accountId="a-1"
                                             onReady={noop} onBet={noop} onLeave={noop} onKick={noop} onLock={noop}/>)

            expect(container.querySelectorAll(".clash-slot--flash")).toHaveLength(1)
            expect(screen.getByText("Short")).toBeTruthy()
            expect(screen.getByRole("status").textContent).toBe("Holds 12 of 30 tiles")
        } finally {
            vi.useRealTimers()
        }
    })

    it("tells a short player why, even with no count from a refused start", () => {
        const short = {...player("a-1", "fr", false, 30), short: true}
        render(<Room clash={clashOf([short, player("a-3", "de")])} accountId="a-1"
                     onReady={noop} onBet={noop} onLeave={noop} onKick={noop} onLock={noop}/>)

        expect(screen.getByRole("status").textContent).toBe("You no longer hold all the tiles you bet.")
    })

    it("asks the organiser before its leave calls the clash off, and lets another player leave at once", () => {
        const onLeave = vi.fn()
        const {rerender} = render(<Room clash={clashOf([player("a-1", "fr"), player("a-3", "de")])} accountId="a-1"
                                        onReady={noop} onBet={noop} onLeave={onLeave} onKick={noop} onLock={noop}/>)

        fireEvent.click(screen.getByRole("button", {name: "Leave"}))
        expect(onLeave).not.toHaveBeenCalled()
        expect(screen.getByText("The clash is called off for everyone.")).toBeTruthy()
        fireEvent.click(screen.getAllByRole("button", {name: "Leave"}).at(-1)!)
        expect(onLeave).toHaveBeenCalledTimes(1)

        rerender(<Room clash={clashOf([player("a-1", "fr"), player("a-3", "de")])} accountId="a-3"
                       onReady={noop} onBet={noop} onLeave={onLeave} onKick={noop} onLock={noop}/>)
        fireEvent.click(screen.getByRole("button", {name: "Leave"}))
        expect(onLeave).toHaveBeenCalledTimes(2)
    })
})

describe("the mode card", () => {
    const rules: ClashRules = {
        organiserLevel: 12, regionSharePercent: 50, leastRegionTiles: 20, mostBet: 1000, mostTeamSize: 3, mostCountries: 2,
        freeOrganised: 1, freeJoined: 3, startDelayMs: 5000, games: ["plane", "loop", "flag"],
    }
    const backend = Promise.resolve(BACKEND)
    const place = () => <ClashesPlace backend={backend} accountId="a-1" country="fr"/>

    const ground = {
        board: "earth-2", positions: new Float32Array(60).fill(1), province: new Array(20).fill(7),
        provinceTiles: {7: 20}, provinceLandmass: [], landmassCodes: [],
    } as unknown as BoardGround
    const opener = (join = vi.fn(() => Promise.resolve()), create = vi.fn(() => Promise.resolve())) => ({
        ...BACKEND, join, create, mine: () => Promise.resolve(undefined),
        heldTiles: () => Promise.resolve({board: "earth-2", tiles: Array.from({length: 20}, (_, i) => i + 1)}),
    }) as unknown as ClashesBackend
    const fresh = (clashes = {}) => {
        useClashes.setState({rules, clashes})
        useGuides.setState({known: true, marks: NO_MARKS, unsent: []})
        useClashDoor.getState().serve(true, () => ground)
    }
    const at = (backend: ClashesBackend) => <ClashesPlace backend={Promise.resolve(backend)} accountId="a-1" country="fr" level={12}/>
    const pickBuyIn = async (count: number) => {
        const slider = await screen.findByRole<HTMLInputElement>("slider", {name: "Buy-in"})
        await waitFor(() => expect(slider.disabled).toBe(false))
        fireEvent.change(slider, {target: {value: String(count)}})
    }

    beforeAll(() => import("./ClashModeCard.tsx"))
    afterEach(() => useClashDoor.setState({draft: undefined, ground: () => undefined, modeCard: undefined}))

    it.each([
        ["Loop battle", "loop", "loopClash"],
        ["Flag Chase", "flag", "flagClash"],
    ] as const)("shows %s on its first open and opens the picked game after Got it", async (name, game, guide) => {
        const create = vi.fn(() => Promise.resolve())
        fresh()
        render(at(opener(undefined, create)))

        fireEvent.click(await screen.findByRole("button", {name: "Open a clash"}))
        expect(screen.queryByRole("button", {name: "Got it"})).toBeNull()
        const pick = await screen.findByRole("radio", {name})
        fireEvent.click(pick)
        expect(pick.getAttribute("aria-checked")).toBe("true")
        await pickBuyIn(3)
        fireEvent.click(screen.getByRole("button", {name: "Open the clash (3 tiles)"}))
        expect(create).not.toHaveBeenCalled()
        fireEvent.click(await screen.findByRole("button", {name: "Got it"}))

        expect(create).toHaveBeenCalledWith(7, game, 1, 3, "simple")
        expect(marked(useGuides.getState().marks, guide, "mode")).toBe(true)
        expect(marked(useGuides.getState().marks, "clash", "mode")).toBe(false)
    })

    it("tells the region rule at the region, the risk at the bet, and the cost at Open the clash", async () => {
        fresh()
        useClashes.setState({allowance: {organised: 0, joined: 0, dayEndsAt: 0}})
        render(at({...opener(), allowance: () => Promise.resolve({organised: 0, joined: 0, dayEndsAt: 0})} as ClashesBackend))

        fireEvent.click(await screen.findByRole("button", {name: "Open a clash"}))

        expect(await screen.findByText("Clashes open only in regions of 20+ tiles where you hold over 50%.")).toBeTruthy()
        expect(screen.getByText("You only risk the tiles you bet.")).toBeTruthy()
        expect(screen.getByText("Free · 1 of 1 left today")).toBeTruthy()
        expect(screen.queryByText("You can open clashes from level 12.")).toBeNull()
    })

    it("tells the rule where the player looks when no region qualifies, with the level when it is too low", async () => {
        fresh()
        const none = {...opener(), heldTiles: () => Promise.resolve({board: "earth-2", tiles: [1, 2, 3]})} as unknown as ClashesBackend
        const {unmount} = render(at(none))

        expect(await screen.findByText("Clashes open only in regions of 20+ tiles where you hold over 50%.")).toBeTruthy()
        expect(screen.queryByRole("button", {name: "Open a clash"})).toBeNull()
        expect(screen.queryByText("You can open clashes from level 12.")).toBeNull()
        unmount()

        render(<ClashesPlace backend={Promise.resolve(opener())} accountId="a-1" country="fr" level={11}/>)
        expect(await screen.findByText("You can open clashes from level 12.")).toBeTruthy()
        expect(screen.getByText("Clashes open only in regions of 20+ tiles where you hold over 50%.")).toBeTruthy()
    })

    it("opens the only offered game without a picker or a repeat guide", async () => {
        const create = vi.fn(() => Promise.resolve())
        fresh()
        useClashes.setState({rules: {...rules, games: ["flag"]}})
        useGuides.getState().mark("flagClash", "mode")
        render(at(opener(undefined, create)))

        fireEvent.click(await screen.findByRole("button", {name: "Open a clash"}))
        const open = await screen.findByRole<HTMLButtonElement>("button", {name: "Open the clash (0 tiles)"})
        await waitFor(() => expect(open.disabled).toBe(false))
        expect(screen.queryByRole("radiogroup", {name: "Game"})).toBeNull()
        fireEvent.click(open)
        expect(create).toHaveBeenCalledWith(7, "flag", 1, 0, "simple")
    })

    it("defaults to Simple and preserves Custom through a remount of the open form", async () => {
        const create = vi.fn(() => Promise.resolve())
        fresh()
        useGuides.getState().mark("clash", "mode")
        const backend = opener(undefined, create)
        const {unmount} = render(at(backend))
        fireEvent.click(await screen.findByRole("button", {name: "Open a clash"}))
        expect(screen.getByRole("radio", {name: "Simple"}).getAttribute("aria-checked")).toBe("true")
        expect(screen.getByText(/Everyone joins ready/)).toBeTruthy()
        await pickBuyIn(3)
        fireEvent.click(screen.getByRole("radio", {name: "Custom"}))
        unmount()

        render(at(backend))
        expect((await screen.findByRole("radio", {name: "Custom"})).getAttribute("aria-checked")).toBe("true")
        expect(screen.getByText("Each player sets their own bet and taps Ready.")).toBeTruthy()
        await waitFor(() => expect(screen.getByRole<HTMLInputElement>("slider", {name: "Your bet"}).value).toBe("3"))
        fireEvent.click(screen.getByRole("button", {name: "Open the clash"}))
        expect(create).toHaveBeenCalledWith(7, "plane", 1, 3, "custom")
    })

    it("shows the individual buy-in before Join and explains an incomplete stake", async () => {
        const open = {...clashOf([player("a-4", "de")]), organiser: "a-4", buyIn: 10}
        fresh({[open.id]: open})
        useGuides.getState().mark("clash", "mode")
        const join = vi.fn().mockRejectedValue(new ClashRefused("shortBet"))
        render(at(opener(join)))
        const button = await screen.findByRole("button", {name: "Join", description: /Buy-in · 10 tiles.*Everyone joins ready/})
        fireEvent.click(button)

        expect(join).toHaveBeenCalledWith(open.id, 10)
        expect(await screen.findByText("You don’t have enough free tiles for this bet.")).toBeTruthy()
        expect(screen.queryByRole("button", {name: "Ready"})).toBeNull()
    })

    it("shows the clash's own game card to a joiner", async () => {
        const join = vi.fn(() => Promise.resolve())
        const open = {...clashOf([player("a-4", "de")]), id: "l-4", organiser: "a-4", game: "loop" as const}
        fresh({[open.id]: open})
        useGuides.getState().mark("clash", "mode")
        render(at(opener(join)))

        fireEvent.click(await screen.findByRole("button", {name: "Join"}))
        expect(join).not.toHaveBeenCalled()
        expect(await screen.findByText("Fly loops to take land, cut their trails")).toBeTruthy()
        fireEvent.click(await screen.findByRole("button", {name: "Got it"}))
        expect(join).toHaveBeenCalledWith("l-4", undefined)
    })

    it("shows a seated player the new game's card at Ready, after the organiser changed the game", async () => {
        const markReady = vi.fn(() => Promise.resolve())
        const seated = {...clashOf([player("a-4", "de"), {...player("a-1", "fr"), ready: false}]), id: "l-5", organiser: "a-4", game: "loop" as const}
        fresh({[seated.id]: seated})
        useGuides.getState().mark("clash", "mode")
        useClashes.setState({mine: seated.id})
        render(at({...opener(), markReady, mine: () => Promise.resolve(seated)} as unknown as ClashesBackend))

        fireEvent.click(await screen.findByRole("button", {name: "Ready"}))
        expect(markReady).not.toHaveBeenCalled()
        expect(await screen.findByText("Fly loops to take land, cut their trails")).toBeTruthy()
        fireEvent.click(await screen.findByRole("button", {name: "Got it"}))
        expect(markReady).toHaveBeenCalledWith("l-5")
        useClashes.setState({mine: undefined})
    })

    it("stands in front of a first Join, which joins after Got it", async () => {
        const join = vi.fn(() => Promise.resolve())
        const open = {...clashOf([player("a-4", "de")]), id: "l-4", organiser: "a-4"}
        fresh({[open.id]: open})
        render(at(opener(join)))

        fireEvent.click(await screen.findByRole("button", {name: "Join"}))
        expect(join).not.toHaveBeenCalled()
        fireEvent.click(await screen.findByRole("button", {name: "Got it"}))

        expect(join).toHaveBeenCalledWith("l-4", undefined)
    })

    it("closed another way, carries on with nothing, and lets the next tap through", async () => {
        const join = vi.fn(() => Promise.resolve())
        const open = {...clashOf([player("a-4", "de")]), id: "l-4", organiser: "a-4"}
        fresh({[open.id]: open})
        render(at(opener(join)))

        fireEvent.click(await screen.findByRole("button", {name: "Join"}))
        fireEvent.click(await screen.findByRole("button", {name: "Close"}))
        expect(join).not.toHaveBeenCalled()
        expect(marked(useGuides.getState().marks, "clash", "mode")).toBe(true)

        fireEvent.click(screen.getByRole("button", {name: "How a clash works"}))
        await screen.findByRole("button", {name: "Got it"})
        fireEvent.keyDown(document, {key: "Escape"})
        expect(screen.queryByRole("button", {name: "Got it"})).toBeNull()
        fireEvent.click(screen.getByRole("button", {name: "How a clash works"}))
        fireEvent.click(document.querySelector(".modal")!)
        expect(screen.queryByRole("button", {name: "Got it"})).toBeNull()
        expect(join).not.toHaveBeenCalled()
        expect(useClashDoor.getState().draft).toBeUndefined()

        fireEvent.click(screen.getByRole("button", {name: "Join"}))
        expect(join).toHaveBeenCalledWith("l-4", undefined)
    })

    it("waits for the account's marks", async () => {
        useClashes.setState({rules})
        render(place())

        expect(await screen.findByRole("button", {name: "How a clash works"})).toBeTruthy()
        expect(screen.queryByRole("button", {name: "Got it"})).toBeNull()
    })
})

describe("the list", () => {
    const rules: ClashRules = {
        organiserLevel: 12, regionSharePercent: 50, leastRegionTiles: 20, mostBet: 1000, mostTeamSize: 3, mostCountries: 3,
        freeOrganised: 1, freeJoined: 3, startDelayMs: 5000, games: ["plane", "loop"],
    }
    const backend = Promise.resolve(BACKEND)

    it("shows the viewer's own country full with its flag and seats, never Full while a place is open", async () => {
        const ownFull = {...clashOf([player("a-2", "fr"), player("a-3", "de")]), id: "l-1", organiser: "a-2", teamSize: 1}
        const open = {...clashOf([player("a-4", "de")]), id: "l-2", organiser: "a-4", teamSize: 1}
        useClashes.setState({rules, clashes: {[ownFull.id]: ownFull, [open.id]: open}})
        render(<ClashesPlace backend={backend} accountId="a-1" country="fr"/>)

        await screen.findByRole("button", {name: "Join"})
        const chips = document.querySelectorAll(".clashes-full")
        expect([...chips].map((chip) => chip.textContent)).toEqual(["1/1"])
        expect(chips[0].querySelector(".country-flag")).toBeTruthy()
        expect(screen.getAllByRole("button", {name: "Join"})).toHaveLength(1)
        expect(screen.queryByText("Full")).toBeNull()
    })

    it("offers no Join to a player the organiser kicked out", async () => {
        const out = {...clashOf([player("a-4", "de")]), id: "l-3", organiser: "a-4", kicked: ["a-1"]}
        useClashes.setState({rules, clashes: {[out.id]: out}})
        render(<ClashesPlace backend={backend} accountId="a-1" country="fr"/>)

        expect(await screen.findByText("Kicked out")).toBeTruthy()
        expect(screen.queryByRole("button", {name: "Join"})).toBeNull()
    })

    it("offers Watch on a fighting clash to anyone outside it, the open ones first", async () => {
        const open = {...clashOf([player("a-4", "de")]), id: "l-5", organiser: "a-4", openedAt: 1}
        const locked = {...clashOf([player("a-2", "fr"), player("a-3", "de")]), id: "l-6", organiser: "a-2", phase: "locked" as const, openedAt: 3}
        const playing = {...clashOf([player("a-5", "it"), player("a-6", "de")]), id: "l-7", organiser: "a-5", phase: "playing" as const, openedAt: 2}
        useClashes.setState({rules, clashes: {[open.id]: open, [locked.id]: locked, [playing.id]: playing}})
        render(<ClashesPlace backend={backend} accountId="a-1" country="fr"/>)

        const watches = await screen.findAllByRole("button", {name: "Watch"})
        expect(watches).toHaveLength(2)
        expect(screen.getAllByRole("button", {name: /^(Join|Watch)$/}).map((button) => button.textContent)).toEqual(["Join", "Watch", "Watch"])
        useScreen.getState().setMenuOpen(true)
        fireEvent.click(watches[0])
        expect(useClashDoor.getState().watching).toEqual({clashId: "l-6", live: false})
        expect(useScreen.getState().menuOpen).toBe(false)
        fireEvent.click(watches[1])
        expect(useClashDoor.getState().watching).toEqual({clashId: "l-7", live: true})
        useClashDoor.getState().watch(undefined)
    })

    it("offers Watch to a guest, whose account the page does not know, and none to a player of the clash", async () => {
        const playing = {...clashOf([player("a-5", "it"), player("a-6", "de")]), id: "l-8", organiser: "a-5", phase: "playing" as const}
        useClashes.setState({rules, clashes: {[playing.id]: playing}})
        const {rerender} = render(<ClashesPlace backend={backend} country="fr"/>)

        expect(await screen.findByRole("button", {name: "Watch"})).toBeTruthy()
        rerender(<ClashesPlace backend={backend} accountId="a-6" country="de"/>)
        expect(screen.queryByRole("button", {name: "Watch"})).toBeNull()
    })

    it("offers no Join once the day's joins are used, and says so", async () => {
        const open = {...clashOf([player("a-4", "de")]), id: "l-4", organiser: "a-4"}
        const used = {allowance: () => Promise.resolve({organised: 0, joined: 3, dayEndsAt: 0})} as unknown as ClashesBackend
        useClashes.setState({rules, clashes: {[open.id]: open}})
        render(<ClashesPlace backend={Promise.resolve(used)} accountId="a-1" country="fr"/>)

        expect(await screen.findByText("You joined all of today's clashes.")).toBeTruthy()
        expect(screen.queryByRole("button", {name: "Join"})).toBeNull()
    })

    it("always shows the day's opens and joins left, when the new day starts, and the cost at each Join", async () => {
        const open = {...clashOf([player("a-4", "de")]), id: "l-4", organiser: "a-4"}
        const dayEndsAt = Date.now() + 2 * 3_600_000 + 60_000
        const fresh = {allowance: () => Promise.resolve({organised: 0, joined: 0, dayEndsAt})} as unknown as ClashesBackend
        useClashes.setState({rules, clashes: {[open.id]: open}})
        render(<ClashesPlace backend={Promise.resolve(fresh)} accountId="a-1" country="fr"/>)

        expect(await screen.findByText("Opens 1/1")).toBeTruthy()
        expect(screen.getByText("Joins 3/3")).toBeTruthy()
        expect(screen.getByText(/^New day in 2h 0[01]m$/)).toBeTruthy()
        expect(screen.getByText("Free · 3 of 3 left today")).toBeTruthy()
    })

    it("at 0 left, hides Join and its cost, says why, and still counts", async () => {
        const open = {...clashOf([player("a-4", "de")]), id: "l-4", organiser: "a-4"}
        const used = {allowance: () => Promise.resolve({organised: 1, joined: 3, dayEndsAt: Date.now() + 60_000})} as unknown as ClashesBackend
        useClashes.setState({rules, clashes: {[open.id]: open}})
        render(<ClashesPlace backend={Promise.resolve(used)} accountId="a-1" country="fr"/>)

        expect(await screen.findByText("Joins 0/3")).toBeTruthy()
        expect(screen.getByText("Opens 0/1").className).toContain("clashes-day-count--out")
        expect(screen.getByText("You played all of today's clashes.")).toBeTruthy()
        expect(screen.queryByRole("button", {name: "Join"})).toBeNull()
        expect(screen.queryByText(/^Free/)).toBeNull()
    })

    it("drops the new day's time once the day has ended", async () => {
        const ended = {allowance: () => Promise.resolve({organised: 0, joined: 0, dayEndsAt: Date.now() - 1_000})} as unknown as ClashesBackend
        useClashes.setState({rules, clashes: {}})
        render(<ClashesPlace backend={Promise.resolve(ended)} accountId="a-1" country="fr"/>)

        expect(await screen.findByText("Joins 3/3")).toBeTruthy()
        expect(screen.queryByText(/^New day in/)).toBeNull()
    })

    it("counts as the server counts: a cancelled clash it no longer counts gives the open back", async () => {
        const open = {...clashOf([player("a-4", "de")]), id: "l-4", organiser: "a-4"}
        const counts = [{organised: 1, joined: 0, dayEndsAt: 0}, {organised: 0, joined: 0, dayEndsAt: 0}]
        const backend = {
            allowance: () => Promise.resolve(counts.shift() ?? {organised: 0, joined: 1, dayEndsAt: 0}),
            join: () => Promise.resolve(),
            mine: () => Promise.resolve(undefined),
        } as unknown as ClashesBackend
        useClashes.setState({rules, clashes: {[open.id]: open}})
        render(<ClashesPlace backend={Promise.resolve(backend)} accountId="a-1" country="fr"/>)
        expect(await screen.findByText("Opens 0/1")).toBeTruthy()

        fireEvent.click(screen.getByRole("button", {name: "Join"}))

        expect(await screen.findByText("Opens 1/1")).toBeTruthy()
    })

    it("reads the day's counts again when the player's clash locks or ends, though another player moved it", async () => {
        const mine = {...clashOf([player("a-1", "fr"), player("a-4", "de")]), organiser: "a-1"}
        const counts = [{organised: 0, joined: 0, dayEndsAt: 0}, {organised: 1, joined: 0, dayEndsAt: 0}]
        const allowance = vi.fn(() => Promise.resolve(counts.shift() ?? {organised: 1, joined: 0, dayEndsAt: 0}))
        const backend = {allowance, mine: () => Promise.resolve(undefined)} as unknown as ClashesBackend
        useClashes.setState({rules, clashes: {[mine.id]: mine}, mine: mine.id})
        render(<ClashesPlace backend={Promise.resolve(backend)} accountId="a-1" country="fr"/>)
        await vi.waitFor(() => expect(allowance).toHaveBeenCalledTimes(1))

        act(() => useClashes.setState({clashes: {[mine.id]: {...mine, phase: "locked"}}}))
        await vi.waitFor(() => expect(allowance).toHaveBeenCalledTimes(2))
        act(() => useClashes.setState({clashes: {}, mine: undefined}))

        expect(await screen.findByText("Opens 0/1")).toBeTruthy()
        expect(allowance).toHaveBeenCalledTimes(3)
    })

    it("shows no counts to a guest", async () => {
        useClashes.setState({rules, clashes: {}, allowance: {organised: 0, joined: 0, dayEndsAt: 0}})
        render(<ClashesPlace backend={backend} country="fr"/>)

        expect(await screen.findByRole("button", {name: "How a clash works"})).toBeTruthy()
        expect(screen.queryByText(/^Joins/)).toBeNull()
    })
})

