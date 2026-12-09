import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import type {Settings} from "../../domain/roomSettings.ts"
import {type Pick, type PickMemory, type Saving, sessionPicks, SETTLE_MS, SettingsSaver} from "./settingsSaver.ts"

const served: Settings = {lengthMs: 600_000, seatCount: 12, seatsPerNation: 3, bots: "normal", size: "medium", knockOut: "blank"}

type Sent = {settings: Settings, answer: (saving: Saving) => void, fail: () => void}

function memoryOf(kept?: Pick): PickMemory & {kept?: Pick} {
    const memory: PickMemory & {kept?: Pick} = {
        kept,
        read: () => memory.kept,
        write: (_room, pick) => {
            memory.kept = pick
        },
    }
    return memory
}

function saverOf(memory = memoryOf()) {
    const sent: Sent[] = []
    const refused: [Settings, string][] = []
    const saver = new SettingsSaver({
        room: "m",
        save: (settings) => new Promise<Saving>((resolve, reject) => {
            sent.push({settings, answer: resolve, fail: () => reject(new Error("offline"))})
        }),
        onRefused: (settings, failure) => refused.push([settings, failure]),
        onChange: () => {},
        memory,
    })
    return {saver, sent, refused, memory}
}

const settled = () => vi.advanceTimersByTimeAsync(0)

beforeEach(() => {
    vi.useFakeTimers()
    vi.spyOn(console, "error").mockImplementation(() => {})
})

afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
})

describe("SettingsSaver", () => {
    it("shows a pick at once and sends it", () => {
        const {saver, sent} = saverOf()
        const pick = {...served, seatCount: 4, seatsPerNation: 2}

        saver.pick(pick, 3)

        expect(saver.picked()).toEqual({settings: pick, asked: 3})
        expect(sent.map((each) => each.settings)).toEqual([pick])
    })

    it("keeps the pick while an older state of the room comes, and drops it when the room names it", async () => {
        const {saver, sent} = saverOf()
        const pick = {...served, bots: "hard" as const}
        saver.pick(pick, 3)

        saver.served(served)
        expect(saver.picked()?.settings).toEqual(pick)

        sent[0].answer({kind: "done"})
        await settled()
        saver.served(served)
        expect(saver.picked()?.settings).toEqual(pick)

        saver.served(pick)
        expect(saver.picked()).toBeUndefined()
    })

    it("sends one save at a time, and after it the newest pick alone: the last tap wins", async () => {
        const {saver, sent} = saverOf()
        const taps = [4, 6, 8, 12, 16].map((seatCount) => ({...served, seatCount, seatsPerNation: 2}))

        for (const tap of taps) saver.pick(tap, 2)
        expect(sent).toHaveLength(1)

        sent[0].answer({kind: "done"})
        await settled()

        expect(sent.map((each) => each.settings.seatCount)).toEqual([4, 16])
        expect(saver.picked()?.settings.seatCount).toBe(16)

        saver.served(taps[0])
        expect(saver.picked()?.settings.seatCount).toBe(16)
    })

    it("puts the room's settings back on a refusal, and says which pick and why", async () => {
        const {saver, sent, refused} = saverOf()
        const pick = {...served, seatCount: 4, seatsPerNation: 1}
        saver.pick(pick, 1)

        sent[0].answer({kind: "refused"})
        await settled()

        expect(saver.picked()).toBeUndefined()
        expect(refused).toEqual([[pick, "refused"]])
    })

    it("reads a save with no answer as lost", async () => {
        const {saver, sent, refused} = saverOf()
        saver.pick({...served, bots: "easy"}, 3)

        sent[0].fail()
        await settled()

        expect(saver.picked()).toBeUndefined()
        expect(refused.map(([, failure]) => failure)).toEqual(["lost"])
    })

    it("says nothing of a refused save a newer pick replaced, and sends the newer", async () => {
        const {saver, sent, refused} = saverOf()
        saver.pick({...served, seatCount: 4, seatsPerNation: 1}, 1)
        const newer = {...served, lengthMs: 180_000}
        saver.pick(newer, 1)

        sent[0].answer({kind: "refused"})
        await settled()

        expect(refused).toEqual([])
        expect(sent.map((each) => each.settings)).toEqual([{...served, seatCount: 4, seatsPerNation: 1}, newer])
    })

    it("drops a saved pick the room's state never names", async () => {
        const {saver, sent} = saverOf()
        saver.pick({...served, bots: "easy"}, 3)
        sent[0].answer({kind: "done"})
        await settled()

        await vi.advanceTimersByTimeAsync(SETTLE_MS)

        expect(saver.picked()).toBeUndefined()
    })

    it("sends again the pick a reload onto another map overtook", () => {
        const pick = {settings: {...served, size: "big" as const, bots: "hard" as const}, asked: 3}
        const {saver, sent} = saverOf(memoryOf(pick))

        expect(saver.picked()).toEqual(pick)
        expect(sent.map((each) => each.settings)).toEqual([pick.settings])
    })

    it("keeps the pick for the tab until the room names it", () => {
        const {saver, memory} = saverOf()
        const pick = {...served, size: "big" as const}
        saver.pick(pick, 3)
        expect(memory.kept).toEqual({settings: pick, asked: 3})
    })
})

describe("sessionPicks", () => {
    it("keeps a pick for its room alone", () => {
        const values = new Map<string, string>()
        const storage = {
            getItem: (key: string) => values.get(key) ?? null,
            setItem: (key: string, value: string) => void values.set(key, value),
            removeItem: (key: string) => void values.delete(key),
        } as Storage
        const picks = sessionPicks(() => storage)

        picks.write("m", {settings: served, asked: 3})
        expect(picks.read("m")).toEqual({settings: served, asked: 3})
        expect(picks.read("other")).toBeUndefined()

        picks.write("m", undefined)
        expect(picks.read("m")).toBeUndefined()
    })
})
