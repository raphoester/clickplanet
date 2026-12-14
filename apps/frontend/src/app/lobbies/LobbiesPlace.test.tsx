// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import type {LobbiesBackend, Lobby, LobbyPlayer, LobbyRules} from "../../backends/lobbies.ts"
import {marked, NO_MARKS} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {Room} from "./ClashRoom.tsx"
import LobbiesPlace from "./LobbiesPlace.tsx"
import {flashKey, useLobbies} from "./lobbiesStore.ts"

const player = (accountId: string, country: string, ready = true, count = 10): LobbyPlayer =>
    ({accountId, country, bet: {epicentre: count ? 5 : 0, count}, ready, short: false, stake: []})

const lobbyOf = (players: LobbyPlayer[]): Lobby => ({
    id: "l-1", version: 4, organiser: "a-1", board: "earth-2", province: 173, centre: 5, teamSize: 2, phase: "open",
    players, openedAt: 1,
})

const noop = () => undefined

afterEach(() => {
    cleanup()
    useLobbies.setState(useLobbies.getInitialState(), true)
    useGuides.setState({known: false, marks: NO_MARKS, unsent: []})
})

describe("the room", () => {
    it("lets the organiser start once every country is full and every player ready", () => {
        const four = [player("a-1", "fr"), player("a-2", "fr"), player("a-3", "de"), player("a-4", "de")]
        render(<Room lobby={lobbyOf(four)} accountId="a-1" onReady={noop} onBet={noop} onLeave={noop} onKick={noop} onLock={noop}/>)

        expect((screen.getByRole("button", {name: "Start"}) as HTMLButtonElement).disabled).toBe(false)
        expect(screen.getAllByRole("button", {name: /^Kick/})).toHaveLength(3)
    })

    it("holds the start while a seat is empty or a player not ready, and shows the empty seat", () => {
        const three = [player("a-1", "fr"), player("a-2", "fr", false), player("a-3", "de")]
        render(<Room lobby={lobbyOf(three)} accountId="a-1" onReady={noop} onBet={noop} onLeave={noop} onKick={noop} onLock={noop}/>)

        expect((screen.getByRole("button", {name: "Start"}) as HTMLButtonElement).disabled).toBe(true)
        expect(screen.getAllByText("Empty seat")).toHaveLength(1)
    })

    it("shows no start nor kick to a player who did not organise", () => {
        render(<Room lobby={lobbyOf([player("a-1", "fr"), player("a-3", "de")])} accountId="a-3"
                     onReady={noop} onBet={noop} onLeave={noop} onKick={noop} onLock={noop}/>)

        expect(screen.queryByRole("button", {name: "Start"})).toBeNull()
        expect(screen.queryByRole("button", {name: /^Kick/})).toBeNull()
    })

    it("flashes a bet that just changed, and marks a short bet with what its player holds", () => {
        vi.useFakeTimers({now: 10_000})
        try {
            const short = {...player("a-1", "fr", false, 30), short: true}
            useLobbies.setState({
                flashes: {[flashKey("l-1", "a-3")]: 9_500},
                shorts: {[flashKey("l-1", "a-1")]: {count: 30, held: 12}},
            })
            const {container} = render(<Room lobby={lobbyOf([short, player("a-3", "de")])} accountId="a-1"
                                             onReady={noop} onBet={noop} onLeave={noop} onKick={noop} onLock={noop}/>)

            expect(container.querySelectorAll(".clash-slot--flash")).toHaveLength(1)
            expect(screen.getByText("Short")).toBeTruthy()
            expect(screen.getByRole("status").textContent).toBe("Holds 12 of 30 tiles")
        } finally {
            vi.useRealTimers()
        }
    })
})

describe("the mode card", () => {
    const rules: LobbyRules = {
        organiserLevel: 12, regionSharePercent: 50, leastRegionTiles: 20, mostBet: 1000, mostTeamSize: 3, mostCountries: 2,
        freeOrganised: 1, freeJoined: 3, startDelayMs: 5000,
    }
    const backend = Promise.resolve({} as LobbiesBackend)
    const place = () => <LobbiesPlace backend={backend} accountId="a-1" country="fr" onRegion={noop}/>

    it("shows before the account's first clash, once, and again only when asked", async () => {
        useLobbies.setState({rules})
        useGuides.setState({known: true, marks: NO_MARKS, unsent: []})
        const {rerender} = render(place())

        fireEvent.click(await screen.findByRole("button", {name: "Got it"}))
        expect(marked(useGuides.getState().marks, "clash", "mode")).toBe(true)
        rerender(place())
        expect(screen.queryByRole("button", {name: "Got it"})).toBeNull()

        fireEvent.click(screen.getByRole("button", {name: "How a clash works"}))
        expect(await screen.findByRole("button", {name: "Got it"})).toBeTruthy()
    })

    it("waits for the account's marks", async () => {
        useLobbies.setState({rules})
        render(place())

        expect(await screen.findByRole("button", {name: "How a clash works"})).toBeTruthy()
        expect(screen.queryByRole("button", {name: "Got it"})).toBeNull()
    })
})
