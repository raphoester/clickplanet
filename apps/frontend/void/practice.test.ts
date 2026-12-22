import {Code, ConnectError} from "@connectrpc/connect"
import {describe, expect, it, vi} from "vitest"
import {GetVoidFrontResponse, StrikeVoidResponse, VoidCell, VoidFilament, VoidFront, VoidHeart} from "../src/gen/grpc/planet/v1/planet_pb"
import {type Link, Practice, type Update} from "./practice"

const key = "invitation"
const board = "earth-2"
const target = {id: 14, born: 3}
const tissue = {tileId: target.id, born: target.born, hp: 3, open: true}
const frame = (overrides: Partial<VoidFront> = {}) =>
    new VoidFront({
        board,
        phase: "combat",
        ticks: 64,
        version: 1,
        balanceTenths: 600,
        cells: [tissue],
        ...overrides,
    })
const readFrame = (overrides: Partial<VoidFront> = {}) => new GetVoidFrontResponse({front: frame(overrides)})
const spent = () => new StrikeVoidResponse({accepted: true, front: frame({version: 2, strikes: 1, balanceTenths: 590})})

function fixture() {
    const read = vi.fn<Link["read"]>().mockResolvedValue(readFrame())
    const hit = vi.fn<Link["hit"]>().mockResolvedValue(spent())
    const warn = vi.fn()
    let last: Update
    const practice = new Practice(
        {read, hit},
        key,
        board,
        123,
        snapshot => {
            last = snapshot
        },
        warn
    )
    return {
        read,
        hit,
        warn,
        practice,
        get state() {
            return last.state
        },
        get filaments() {
            return last.scene.Filaments
        },
        get cell() {
            return last.scene.Cells[0]
        },
    }
}

describe("shared practice", () => {
    it("tracks the heart's remaining energy as it spends and becomes exposed", async () => {
        const f = fixture()
        for (const [version, hp, open] of [[1, 96, false], [2, 108, false], [3, 1, true]] as const) {
            f.read.mockResolvedValueOnce(readFrame({
                version,
                cells: [new VoidCell({...tissue, core: target.id, hp, energyCapacity: 144, contracting: version === 2, open})],
                hearts: [new VoidHeart({tileId: target.id, energy: hp, capacity: 144, mature: true})],
            }))
            await f.practice.poll()
            expect(f.cell).toMatchObject({HP: hp, Capacity: 144, Contracting: version === 2, Open: open})
        }
    })

    it("keeps a crossing on clock updates and drops it on the cutting receipt", async () => {
        const f = fixture()
        f.read.mockResolvedValueOnce(readFrame({filaments: [new VoidFilament({fromTile: target.id, toTile: 27, remaining: 3})]}))
        await f.practice.poll()
        expect(f.filaments).toEqual([{From: target.id, To: 27, Remaining: 3}])
        f.read.mockResolvedValueOnce(readFrame({cells: [], ticks: 65}))
        await f.practice.poll()
        expect(f.filaments).toHaveLength(1)
        await f.practice.strike(f.cell)
        expect(f.filaments).toEqual([])
    })

    it("keeps the previous tissue for a clock update and skips a paused practice or an empty wallet", async () => {
        const f = fixture()
        await f.practice.poll()
        const before = f.cell
        f.read.mockResolvedValueOnce(readFrame({ticks: 65, cells: [], balanceTenths: 9}))
        await f.practice.poll()
        expect(f.read).toHaveBeenLastCalledWith(key, 1)
        expect(f.cell).toBe(before)
        await f.practice.strike(f.cell)
        f.read.mockResolvedValueOnce(readFrame({version: 2, paused: true}))
        await f.practice.poll()
        await f.practice.strike(f.cell)
        expect(f.hit).not.toHaveBeenCalled()
    })

    it("keeps the numbered receipt ahead of a slow read, including a failed read", async () => {
        for (const fail of [true, false]) {
            const f = fixture()
            await f.practice.poll()
            let release!: () => void
            f.read.mockImplementationOnce(
                () =>
                    new Promise((resolve, reject) => {
                        release = () => (fail ? reject(new ConnectError("late", Code.Unavailable)) : resolve(readFrame()))
                    })
            )
            const late = f.practice.poll()
            await f.practice.strike(f.cell)
            expect(f.hit).toHaveBeenCalledWith(key, board, target, 1)
            release()
            await late
            expect(f.state.strikes).toBe(1)
            expect(f.state.balanceTenths).toBe(590)
            expect(f.warn).not.toHaveBeenCalled()
        }
    })

    it("sends one hit at a time and drops queued taps after a regrowth", async () => {
        const f = fixture()
        await f.practice.poll()
        let release!: () => void
        f.hit.mockImplementationOnce(
            () =>
                new Promise(resolve => {
                    const receipt = spent()
                    receipt.front!.cells[0].born++
                    release = () => resolve(receipt)
                })
        )
        const first = f.practice.strike(f.cell)
        await f.practice.strike(f.cell)
        await f.practice.strike(f.cell)
        expect(f.hit).toHaveBeenCalledTimes(1)
        release()
        await first
        expect(f.hit).toHaveBeenCalledTimes(1)
        await f.practice.strike(f.cell)
        expect(f.hit).toHaveBeenLastCalledWith(key, board, {id: 14, born: 4}, 2)
    })

    it("discards a lost receipt and requires a fresh read before the next tap", async () => {
        const f = fixture()
        await f.practice.poll()
        f.hit.mockRejectedValueOnce(new ConnectError("timeout", Code.DeadlineExceeded))
        await Promise.all([f.practice.strike(f.cell), f.practice.strike(f.cell)])
        await f.practice.strike(f.cell)
        expect(f.hit).toHaveBeenCalledTimes(1)
        expect(f.warn).toHaveBeenCalledWith(expect.stringMatching(/interrompue/), false)
        f.read.mockResolvedValueOnce(readFrame({version: 2, strikes: 1, balanceTenths: 590}))
        await f.practice.poll()
        expect(f.hit).toHaveBeenCalledTimes(1)
        await f.practice.strike(f.cell)
        expect(f.hit).toHaveBeenLastCalledWith(key, board, target, 2)
    })

    it("never spends a late tap on another event or sends a closed invitation back", async () => {
        for (const code of [Code.NotFound, Code.Unauthenticated, Code.ResourceExhausted]) {
            const f = fixture()
            await f.practice.poll()
            f.read.mockRejectedValueOnce(new ConnectError("refused", code))
            await f.practice.poll()
            expect(f.practice.ended).toBe(true)
            await f.practice.poll()
            await f.practice.strike(f.cell)
            expect(f.read).toHaveBeenCalledTimes(2)
            expect(f.hit).not.toHaveBeenCalled()
            expect(f.warn).toHaveBeenCalledWith(expect.any(String), true)
        }
    })

    it("accepts a final empty map, even after pressing a tile", async () => {
        const f = fixture()
        await f.practice.poll()
        f.hit.mockResolvedValueOnce(new StrikeVoidResponse({front: frame({version: 2, phase: "stopped", cells: []})}))
        await f.practice.strike(f.cell)
        expect(f.practice.ended).toBe(true)
        expect(f.state.phase).toBe("stopped")
        expect(f.state.cells).toHaveLength(0)
    })
})
