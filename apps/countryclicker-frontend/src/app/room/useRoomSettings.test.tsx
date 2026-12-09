// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, renderHook} from "@testing-library/react"
import {type Match, NO_CHARGES} from "../../domain/match.ts"
import {perNationOf, type Settings, settingsOf, withSeatCount} from "../../domain/roomSettings.ts"
import type {PickMemory, Saving} from "./settingsSaver.ts"
import {useRoomSettings} from "./useRoomSettings.ts"

afterEach(cleanup)

const seat = {index: 0, name: "Ada", nation: 0, bot: false, charges: NO_CHARGES, guest: "g1", owner: true}
const nation = {index: 0, flag: "fr", capital: 1, tiles: 0, out: false}
const match: Match = {
    id: "m", board: "d100", phase: "countdown", nations: [nation], seats: [seat],
    seatCount: 12, seatsPerNation: 3, lengthMs: 600_000, bots: "normal", size: "medium", knockOut: "blank", stopped: true,
    offer: {
        lengthsMs: [180_000, 600_000],
        plans: [
            {seatCount: 4, seatsPerNation: 1}, {seatCount: 4, seatsPerNation: 2}, {seatCount: 12, seatsPerNation: 2},
            {seatCount: 12, seatsPerNation: 3}, {seatCount: 12, seatsPerNation: 4}, {seatCount: 16, seatsPerNation: 4},
        ],
        difficulties: ["easy", "normal", "hard"], sizes: ["tiny", "small", "medium", "big", "huge"], knockOuts: ["blank", "taker"],
    },
    owners: new Uint8Array(), shields: new Map(), bombRadius: 0,
    loot: {bombRange: 5, bombRings: 2, held: NO_CHARGES, shieldPerTile: 5}, boxes: new Set(), infected: new Set(), version: 0,
    owner: true, kicked: false, enemyCost: 2,
}

const NO_MEMORY: PickMemory = {read: () => undefined, write: () => {}}

type Sent = {settings: Settings, answer: (saving: Saving) => void}

function room(shown: Match = match) {
    const sent: Sent[] = []
    const save = (_room: string, settings: Settings) => new Promise<Saving>((resolve) => {
        sent.push({settings, answer: resolve})
    })
    const hook = renderHook(({served}) => useRoomSettings(served, save, NO_MEMORY), {initialProps: {served: shown}})
    const view = () => hook.result.current!
    const answer = (index: number, saving: Saving) => act(async () => {
        sent[index].answer(saving)
        await Promise.resolve()
    })
    const serve = (settings: Partial<Match>) => act(() => hook.rerender({served: {...shown, ...settings}}))
    return {sent, view, answer, serve}
}

describe("useRoomSettings", () => {
    it("shows a pick in the render after the tap, before any answer", () => {
        const {view} = room()

        act(() => view().pick({...settingsOf(match), bots: "hard"}, 3))

        expect(view().settings.bots).toBe("hard")
    })

    it("builds the next pick on the one shown, not on the room's older state", async () => {
        const {view, sent, answer} = room()

        act(() => view().pick(withSeatCount(match.offer!, view().settings, 4, view().asked), view().asked))
        act(() => view().pick({...view().settings, seatsPerNation: 1}, 1))
        await answer(0, {kind: "done"})

        expect(sent.map((each) => [each.settings.seatCount, each.settings.seatsPerNation])).toEqual([[4, 2], [4, 1]])
        expect(view().settings).toEqual({...settingsOf(match), seatCount: 4, seatsPerNation: 1})
    })

    it("keeps the pick shown while the room's state of an older save comes", async () => {
        const {view, serve, answer} = room()
        act(() => view().pick({...settingsOf(match), seatCount: 4, seatsPerNation: 2}, 3))
        act(() => view().pick({...view().settings, lengthMs: 180_000}, 3))

        serve({seatCount: 4, seatsPerNation: 2})
        expect(view().settings.lengthMs).toBe(180_000)

        await answer(0, {kind: "done"})
        await answer(1, {kind: "done"})
        serve({seatCount: 4, seatsPerNation: 2, lengthMs: 180_000})
        expect(view().settings).toEqual({...settingsOf(match), seatCount: 4, seatsPerNation: 2, lengthMs: 180_000})
    })

    it("has a seats a nation picked for every seat count, and goes back to the owner's once a count holds it", () => {
        const {view} = room()
        const offer = match.offer!
        const seats = (count: number) => act(() => view().pick(withSeatCount(offer, view().settings, count, view().asked), view().asked))

        seats(16)
        expect(perNationOf(offer, 16)).toContain(view().settings.seatsPerNation)
        seats(4)
        expect(view().settings.seatsPerNation).toBe(2)
        seats(12)
        expect(view().settings.seatsPerNation).toBe(3)
    })

    it("puts the room's settings back on a refusal and says why on the setting picked", async () => {
        const seated = {
            ...match,
            nations: [nation, {...nation, index: 1, flag: "de"}, {...nation, index: 2, flag: "it"}],
            seats: [seat, {...seat, index: 1, nation: 1, guest: "g2", owner: false}, {...seat, index: 2, nation: 2, guest: "g3", owner: false}],
        }
        const {view, answer} = room(seated)
        act(() => view().pick({...settingsOf(match), seatCount: 4, seatsPerNation: 2}, 3))

        await answer(0, {kind: "refused"})

        expect(view().settings).toEqual(settingsOf(match))
        expect(view().refusal).toEqual({setting: "seatCount", text: "3 nations are seated, not 2"})
    })

    it("sends nothing for a tap on the option already picked", () => {
        const {view, sent} = room()
        act(() => view().pick(settingsOf(match), 3))
        expect(sent).toEqual([])
    })

    it("gives no view to a guest who does not own the room", () => {
        const save = vi.fn()
        const {result} = renderHook(() => useRoomSettings({...match, offer: undefined, owner: false}, save, NO_MEMORY))
        expect(result.current).toBeUndefined()
    })
})
