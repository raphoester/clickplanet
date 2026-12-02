// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render} from "@testing-library/react"
import {CoinsRead, CoinsReader} from "../../backends/coins.ts"
import {Mission, MissionSlate} from "../../backends/missions.ts"
import {NO_MISSIONS, useMissions} from "../missions/missionsStore.ts"
import {COINS_READ_AGAIN_MS, useCoins, useCoinsFeed} from "./coinsStore.ts"

const missionRates = {takeFor: {coins: 1, per: 10}, takeIn: {coins: 0, per: 1}}

const answering = (...reads: (CoinsRead | undefined)[]) => {
    const readBalance = vi.fn<() => Promise<CoinsRead | undefined>>(async () => reads[reads.length - 1])
    for (const read of reads) readBalance.mockResolvedValueOnce(read)
    return {readBalance}
}

const bank = (paid: boolean): Mission =>
    ({id: "bank", order: {kind: "takeFor", country: "fr", goal: 180, taken: paid ? 180 : 170}, done: paid, paid})

const day = (...missions: Mission[]): MissionSlate => ({missions, paused: false})

type HarnessProps = {reader: CoinsReader, accountId?: string, linked: boolean}

function Harness({reader, accountId = "account-1", linked}: HarnessProps) {
    useCoinsFeed(reader, {accountId, linked})
    return null
}

const settle = () => act(async () => {})

function comeBack() {
    for (const hidden of [true, false]) {
        Object.defineProperty(document, "hidden", {configurable: true, value: hidden})
        act(() => document.dispatchEvent(new Event("visibilitychange")))
    }
}

afterEach(() => {
    cleanup()
    useCoins.getState().forget()
    useMissions.setState(NO_MISSIONS)
    vi.useRealTimers()
})

describe("useCoinsFeed", () => {
    it("reads the balance and the missions' rates of a signed-in player", async () => {
        const reader = answering({balance: 40, missionRates})
        render(<Harness reader={reader} linked/>)

        await vi.waitFor(() => expect(useCoins.getState().balance).toBe(40))
        expect(useCoins.getState().rates).toEqual(missionRates)
        expect(reader.readBalance).toHaveBeenCalledTimes(1)
    })

    it("reads nothing for a guest, which sees no coins", async () => {
        const reader = answering({balance: 40, missionRates})
        render(<Harness reader={reader} linked={false}/>)
        await settle()

        expect(reader.readBalance).not.toHaveBeenCalled()
        expect(useCoins.getState()).toMatchObject({balance: undefined, rates: {}})
    })

    it("adds the coins of the missions paid at once, then takes the server's number a moment later", async () => {
        vi.useFakeTimers()
        const reader = answering({balance: 40, missionRates}, {balance: 61, missionRates})
        render(<Harness reader={reader} linked/>)
        await settle()
        act(() => useMissions.getState().hear(day(bank(false))))

        act(() => useMissions.getState().hear(day(bank(true))))
        expect(useCoins.getState().balance).toBe(58)
        expect(reader.readBalance).toHaveBeenCalledTimes(1)

        await act(async () => vi.advanceTimersByTimeAsync(COINS_READ_AGAIN_MS))
        expect(reader.readBalance).toHaveBeenCalledTimes(2)
        expect(useCoins.getState().balance).toBe(61)
    })

    it("adds nothing for the first day the page reads, nor for a mission already paid", async () => {
        render(<Harness reader={answering({balance: 40, missionRates})} linked/>)
        await vi.waitFor(() => expect(useCoins.getState().balance).toBe(40))

        act(() => useMissions.getState().hear(day(bank(true))))
        act(() => useMissions.getState().hear(day(bank(true))))

        expect(useCoins.getState().balance).toBe(40)
    })

    it("keeps the coins earned over a read sent before them", async () => {
        let answer: (read: CoinsRead) => void = () => {}
        const reader = answering({balance: 40, missionRates})
        render(<Harness reader={reader} linked/>)
        await vi.waitFor(() => expect(useCoins.getState().balance).toBe(40))
        reader.readBalance.mockImplementationOnce(() => new Promise((resolve) => answer = resolve))
        comeBack()
        act(() => useMissions.getState().hear(day(bank(false))))

        act(() => useMissions.getState().hear(day(bank(true))))
        await act(async () => answer({balance: 40, missionRates: {}}))

        expect(useCoins.getState().balance).toBe(58)
        expect(useCoins.getState().rates).toEqual({})
    })

    it("reads again when the page comes back in view", async () => {
        const reader = answering({balance: 40, missionRates}, {balance: 52, missionRates})
        render(<Harness reader={reader} linked/>)
        await vi.waitFor(() => expect(useCoins.getState().balance).toBe(40))

        comeBack()

        await vi.waitFor(() => expect(useCoins.getState().balance).toBe(52))
        expect(reader.readBalance).toHaveBeenCalledTimes(2)
    })

    it("forgets the coins when the player signs out", async () => {
        const reader = answering({balance: 40, missionRates})
        const {rerender} = render(<Harness reader={reader} linked/>)
        await vi.waitFor(() => expect(useCoins.getState().balance).toBe(40))

        rerender(<Harness reader={reader} linked={false}/>)

        expect(useCoins.getState()).toMatchObject({balance: undefined, rates: {}})
    })
})
