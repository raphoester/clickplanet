// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import MissionsPlace, {MissionsPlaceProps} from "./MissionsPlace.tsx"
import {useLevel} from "../level/levelStore.ts"
import {useCoins} from "../coins/coinsStore.ts"
import {MissionsState, NO_MISSIONS, useMissions} from "./missionsStore.ts"
import {useSeenMissions} from "./seenMissionsStore.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {NO_MARKS} from "../../domain/guides.ts"
import {MissionSlate, Mission} from "../../backends/missions.ts"

const now = Date.UTC(2026, 9, 26, 12, 0)

const mission = (overrides: Partial<Mission>): Mission => ({
    id: "bank",
    order: {kind: "takeFor", country: "fr", goal: 60, taken: 0},
    done: false,
    paid: false,
    ...overrides,
})

const doneBank: Partial<Mission> = {order: {kind: "takeFor", country: "fr", goal: 60, taken: 60}, done: true}

const day = (...missions: Mission[]): {kind: "ready", day: MissionSlate} => ({
    kind: "ready",
    day: {paused: false, missions},
})

function place(state: MissionsState, props: MissionsPlaceProps = {}) {
    useMissions.setState({state})
    return <MissionsPlace {...props}/>
}

beforeEach(() => useGuides.setState({known: true, marks: NO_MARKS, unsent: []}))

afterEach(() => {
    cleanup()
    localStorage.clear()
    useGuides.setState({known: false, marks: NO_MARKS, unsent: []})
    useMissions.setState(NO_MISSIONS)
    useLevel.getState().forget()
    useCoins.getState().forget()
    vi.useRealTimers()
})

describe("MissionsPlace", () => {
    it("lists each mission with its country and how far it went", () => {
        vi.useFakeTimers({now})
        render(place(day(
            mission({id: "bank", order: {kind: "takeFor", country: "fr", goal: 60, taken: 37}}),
            mission({id: "rival", order: {kind: "takeFrom", country: "dz", goal: 40, taken: 3}}),
            mission({id: "ground", order: {kind: "takeIn", country: "br", goal: 200, taken: 0}}),
        )))

        expect(screen.queryByText(/Next mission in/)).toBeNull()
        expect(screen.getByText(/Take 60 tiles for/).textContent).toContain("France")
        expect(screen.getByText(/Take 40 tiles from/).textContent).toContain("Algeria")
        expect(screen.getByText(/Take 200 tiles in/).textContent).toContain("Brazil")
        expect(screen.getByText("37/60")).toBeDefined()
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("says when the next mission comes once the player finished its most", () => {
        vi.useFakeTimers({now})
        render(place({kind: "ready", day: {paused: false, nextAt: now + 3 * 3600_000 + 20 * 60_000, missions: [mission(doneBank)]}}))

        expect(screen.getByText("Next mission in 3h 20m")).toBeDefined()
    })

    it("says the missions are paused while the rules play none", () => {
        render(place({kind: "ready", day: {paused: true, missions: [mission({})]}}))

        expect(screen.getByText("Paused")).toBeDefined()
    })

    it("shows the XP each mission pays, its goal times its kind's rate", () => {
        useLevel.setState({missionRates: {takeFor: {xp: 1, per: 1}, takeFrom: {xp: 3, per: 2}}})
        render(place(day(
            mission({id: "bank", order: {kind: "takeFor", country: "fr", goal: 60, taken: 0}}),
            mission({id: "rival", order: {kind: "takeFrom", country: "dz", goal: 80, taken: 0}}),
            mission({id: "boxes", order: {kind: "catchBoxes", goal: 4, reached: 0}}),
        )))

        expect(screen.getByText("+60 XP")).toBeDefined()
        expect(screen.getByText("+120 XP").classList.contains("chip-xp")).toBe(true)
        expect(screen.getAllByText(/XP/)).toHaveLength(2)
    })

    it("shows the coins each mission pays beside its XP, and none for a kind that pays XP alone", () => {
        useCoins.setState({rates: {takeFrom: {coins: 1, per: 5}, takeIn: {coins: 0, per: 1}}})
        render(place(day(
            mission({id: "rival", order: {kind: "takeFrom", country: "dz", goal: 80, taken: 0}}),
            mission({id: "ground", order: {kind: "takeIn", country: "br", goal: 200, taken: 0}}),
            mission({id: "boxes", order: {kind: "catchBoxes", goal: 4, reached: 0}}),
        )))

        expect(screen.getByRole("img", {name: "16 coins"}).textContent).toBe("+16")
        expect(screen.getAllByRole("img", {name: /coin/})).toHaveLength(1)
    })

    it("shows no coins while the rates are not read, as for a guest", () => {
        render(place(day(mission({id: "rival", order: {kind: "takeFrom", country: "dz", goal: 80, taken: 0}}))))

        expect(screen.queryByRole("img", {name: /coin/})).toBeNull()
    })

    it("shows the flag's mission above the player's, with the points it gives the flag", () => {
        render(place({kind: "ready", day: {
            ...day(mission({})).day,
            flagMission: {id: "flag", order: {kind: "breakShields", country: "dz", goal: 300, reached: 120}, points: 2, done: false},
        }}))

        const flag = screen.getByRole("region", {name: "Flag mission"})
        expect(flag.textContent).toContain("Break 300 shields on tiles held by")
        expect(flag.textContent).toContain("Algeria")
        expect(flag.textContent).toContain("+2 points")
        expect(screen.getByText("120/300")).toBeDefined()
    })

    it("names both countries of a raid, and counts what a feat asks", () => {
        render(place(day(
            mission({id: "raid", order: {kind: "takeFromIn", country: "dz", ground: "br", goal: 60, taken: 7}}),
            mission({id: "bomb", order: {kind: "bombIn", country: "br", goal: 2, reached: 1}}),
            mission({id: "boxes", order: {kind: "catchBoxes", goal: 4, reached: 3}}),
        )))

        expect(screen.getByText(/Take 60 tiles from/).textContent).toMatch(/Algeria in .*Brazil/)
        expect(screen.getByText(/Drop 2 bombs in/).textContent).toContain("Brazil")
        expect(screen.getByText("Catch 4 boxes")).toBeDefined()
        expect(screen.getByText("3/4")).toBeDefined()
    })

    it("asks a guest to sign in to get a mission it finished", () => {
        const onSignIn = vi.fn()
        render(place(day(mission(doneBank)), {onSignIn}))

        fireEvent.click(screen.getByRole("button", {name: "Sign in to get it"}))

        expect(onSignIn).toHaveBeenCalled()
    })

    it("asks a guest with no mission to sign in", () => {
        const onSignIn = vi.fn()
        render(place(day(), {onSignIn}))

        expect(screen.getByText("Sign in to get missions.")).toBeDefined()
        fireEvent.click(screen.getByRole("button", {name: "Sign in"}))

        expect(onSignIn).toHaveBeenCalled()
    })

    it("says so when a signed-in player has no mission", () => {
        render(place(day()))

        expect(screen.getByText("No missions right now.")).toBeDefined()
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("shows a mission done as done, with nothing to press", () => {
        render(place(day(mission({...doneBank, paid: true}), mission({...doneBank, id: "rival"}))))

        expect(screen.getAllByText("Done")).toHaveLength(2)
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("tells what it showed, so the badge forgets it", () => {
        const shown = day(mission({}), mission({...doneBank, id: "rival"}))

        render(place({kind: "loading"}))
        expect(useSeenMissions.getState().seen).toEqual({})
        cleanup()
        render(place(shown))

        expect(useSeenMissions.getState().seen).toEqual({bank: "new", rival: "done"})
    })

    it("says so when the missions could not be read", () => {
        render(place({kind: "failed"}))

        expect(screen.getByRole("alert").textContent).toBe("Your missions could not be loaded.")
    })

    it("offers Go on each mission open with a place, and flies to its target", () => {
        const onGo = vi.fn()
        render(place(day(
            mission({id: "bank", order: {kind: "takeFor", country: "fr", goal: 60, taken: 37}}),
            mission({id: "rival", order: {kind: "takeFrom", country: "dz", goal: 40, taken: 3}}),
            mission({id: "done", order: {kind: "takeIn", country: "br", goal: 200, taken: 200}, done: true, paid: true}),
        ), {onGo}))

        const goes = screen.getAllByRole("button", {name: "Go"})
        expect(goes).toHaveLength(1)
        fireEvent.click(goes[0])
        expect(onGo).toHaveBeenCalledWith({flag: "dz", shielded: false})
    })
})
