// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render} from "@testing-library/react"
import type {ChargesRefresher} from "../../backends/backend.ts"
import {CoinsRead, Offer, CoinsReader, Purchase, PurchaseRefusedError} from "../../backends/coins.ts"
import {Mission, MissionSlate} from "../../backends/missions.ts"
import {NO_CHARGES} from "../../domain/bonus.ts"
import {RULES} from "../../testdata/bonusRules.ts"
import {useBonus} from "../bonus/bonusStore.ts"
import {NO_MISSIONS, useMissions} from "../missions/missionsStore.ts"
import {buy, COINS_READ_AGAIN_MS, CoinsBackend, readOffers, useCoins, useCoinsFeed} from "./coinsStore.ts"

const missionRates = {takeFor: {coins: 1, per: 10}, takeIn: {coins: 0, per: 1}}

const answering = (...reads: (CoinsRead | undefined)[]) => {
    const readBalance = vi.fn<() => Promise<CoinsRead | undefined>>(async () => reads[reads.length - 1])
    for (const read of reads) readBalance.mockResolvedValueOnce(read)
    return {readBalance}
}

const bank = (paid: boolean): Mission =>
    ({id: "bank", order: {kind: "takeFor", country: "fr", goal: 180, taken: paid ? 180 : 170}, done: paid, paid})

const day = (...missions: Mission[]): MissionSlate => ({missions, paused: false})

type HarnessProps = {reader: CoinsReader, accountId?: string, linked: boolean, inventory?: ChargesRefresher}

function Harness({reader, accountId = "account-1", linked, inventory}: HarnessProps) {
    useCoinsFeed(reader, {accountId, linked}, inventory)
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
    useCoins.setState({offers: undefined})
    useBonus.setState(useBonus.getInitialState(), true)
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

const BOMB: Offer = {item: {kind: "charges", charge: "bomb", quantity: 1}, price: {coins: 50}}
const STORAGE: Offer = {item: {kind: "capacity", charge: "shields", level: 1}, price: {coins: 150}}
const SECOND: Offer = {item: {kind: "capacity", charge: "shields", level: 2}, price: {coins: 300}}
const OFFERS: Offer[] = [{item: {kind: "charges", charge: "refill", quantity: 1}, price: {coins: 25}}, BOMB]

type Shop = CoinsBackend & {
    readBalance: ReturnType<typeof vi.fn<() => Promise<CoinsRead | undefined>>>
    readOffers: ReturnType<typeof vi.fn<() => Promise<Offer[]>>>
    buy: ReturnType<typeof vi.fn<(purchase: Purchase) => Promise<number>>>
}

function shop({balance = 120, offers = OFFERS, buys = async () => 70}: {
    balance?: number
    offers?: Offer[]
    buys?: (purchase: Purchase) => Promise<number>
} = {}): Shop {
    return {
        readBalance: vi.fn(async () => ({balance, missionRates})),
        readOffers: vi.fn(async () => offers),
        buy: vi.fn(buys),
        readFlagTime: vi.fn(async () => ({daysPlayed: 0, offers: []})),
        buyFlagTime: vi.fn(),
    }
}

const refused = async (): Promise<number> => {
    throw new PurchaseRefusedError(new Error("refused"))
}

describe("buy", () => {
    beforeEach(() => useBonus.getState().setRules(RULES))

    it("takes the price off at once, then shows the server's balance", async () => {
        let answer: (balance: number) => void = () => {}
        const backend = shop({buys: () => new Promise((resolve) => answer = resolve)})
        useCoins.setState({balance: 120})

        const bought = buy(backend, BOMB)
        expect(useCoins.getState()).toMatchObject({balance: 70, buying: BOMB})
        answer(68)

        expect(await bought).toBe(true)
        expect(useCoins.getState()).toMatchObject({balance: 68, buying: undefined, refused: undefined})
        const [purchase] = backend.buy.mock.calls[0]
        expect(purchase.offer).toEqual(BOMB)
        expect(purchase.requestId).toMatch(/^[0-9a-f-]{36}$/)
    })

    it("sends a new request id for each purchase", async () => {
        const backend = shop()
        useCoins.setState({balance: 120})

        await buy(backend, BOMB)
        await buy(backend, BOMB)

        expect(backend.buy.mock.calls[0][0].requestId).not.toBe(backend.buy.mock.calls[1][0].requestId)
    })

    it("reads the balance again a moment later, for what the hand did not keep", async () => {
        vi.useFakeTimers()
        const backend = shop({balance: 95})
        useCoins.setState({balance: 120})

        await buy(backend, BOMB)
        expect(useCoins.getState().balance).toBe(70)
        expect(backend.readBalance).not.toHaveBeenCalled()

        await vi.advanceTimersByTimeAsync(COINS_READ_AGAIN_MS)
        expect(backend.readBalance).toHaveBeenCalledTimes(1)
        expect(useCoins.getState().balance).toBe(95)
    })

    it("buys one offer at a time", async () => {
        const backend = shop({buys: () => new Promise(() => {})})
        useCoins.setState({balance: 120})

        void buy(backend, BOMB)
        expect(await buy(backend, OFFERS[0])).toBe(false)

        expect(backend.buy).toHaveBeenCalledTimes(1)
    })

    it("blocks a second purchase of the same capacity until reconciliation, then allows a refunded purchase again", async () => {
        vi.useFakeTimers()
        const backend = shop({balance: 450, buys: async () => 300})
        useCoins.setState({balance: 450})

        expect(await buy(backend, STORAGE)).toBe(true)
        expect(await buy(backend, {...STORAGE})).toBe(false)
        expect(backend.buy).toHaveBeenCalledTimes(1)
        await vi.advanceTimersByTimeAsync(COINS_READ_AGAIN_MS)
        expect(useCoins.getState()).toMatchObject({balance: 450, pendingCapacity: []})
        expect(await buy(backend, STORAGE)).toBe(true)
        useCoins.getState().forget()
        expect(useCoins.getState().pendingCapacity).toEqual([])
    })

    it("declines skipped and inactive levels and rechecks the game's rules before spending", async () => {
        const backend = shop({balance: 450, buys: async () => 150})
        useCoins.setState({balance: 450})
        expect(await buy(backend, SECOND)).toBe(false)
        useBonus.getState().setCharges({...NO_CHARGES, storageLevels: {shields: 1}})
        useBonus.getState().setRules({...RULES, storageLimits: {shields: [12, 12, 12]}})
        expect(await buy(backend, SECOND)).toBe(false)
        expect(backend.buy).not.toHaveBeenCalled()
        expect(useCoins.getState().balance).toBe(450)
        useBonus.getState().setRules(RULES)
        expect(await buy(backend, SECOND)).toBe(true)
    })

    it("recovers a missed capacity grant from the inventory and never spends again on an owned upgrade", async () => {
        vi.useFakeTimers()
        const backend = shop({balance: 450, buys: async () => 300})
        const refreshCharges = vi.fn(async () => useBonus.getState().setCharges({...NO_CHARGES, storageLevels: {shields: 1}}))
        render(<Harness reader={backend} linked inventory={{refreshCharges}}/>)
        await settle()

        expect(await buy(backend, STORAGE)).toBe(true)
        expect(refreshCharges).not.toHaveBeenCalled()
        await vi.advanceTimersByTimeAsync(COINS_READ_AGAIN_MS)
        expect(refreshCharges).toHaveBeenCalledOnce()
        expect(await buy(backend, STORAGE)).toBe(false)
        expect(backend.buy).toHaveBeenCalledTimes(1)
        expect(await buy(backend, SECOND)).toBe(true)
        await vi.advanceTimersByTimeAsync(COINS_READ_AGAIN_MS)
        expect(refreshCharges).toHaveBeenCalledTimes(2)
    })

    it("does not settle a pending upgrade on the next account buying the same listing", async () => {
        vi.useFakeTimers()
        const backend = shop({balance: 450, buys: async () => 300})
        let answer: (balance: number) => void = () => {}
        let next: (balance: number) => void = () => {}
        backend.buy.mockImplementationOnce(() => new Promise(resolve => answer = resolve))
        backend.buy.mockImplementationOnce(() => new Promise(resolve => next = resolve))
        useCoins.setState({balance: 500})
        const first = buy(backend, STORAGE)
        useCoins.getState().forget()
        useCoins.setState({balance: 450})
        const second = buy(backend, STORAGE)
        answer(350)
        expect(await first).toBe(false)
        next(300)
        expect(await second).toBe(true)
        expect(useCoins.getState().balance).toBe(300)
    })

    it("releases the upgrade after a refusal and refreshes ownership in case another tab bought it", async () => {
        const backend = shop({balance: 450, buys: refused, offers: [STORAGE]})
        const refreshCharges = vi.fn(async () => {})
        useCoins.setState({balance: 450, inventory: {refreshCharges}})
        expect(await buy(backend, STORAGE)).toBe(false)
        expect(refreshCharges).toHaveBeenCalledOnce()
        expect(useCoins.getState()).toMatchObject({balance: 450, pendingCapacity: [], buying: undefined})
    })

    it("puts the price back on a refusal, and says the price changed when the offer is no longer on sale", async () => {
        const backend = shop({buys: refused, offers: [{...BOMB, price: {coins: 60}}]})
        useCoins.setState({balance: 120, offers: OFFERS})

        expect(await buy(backend, BOMB)).toBe(false)

        expect(useCoins.getState()).toMatchObject({
            balance: 120, buying: undefined, refused: {offer: BOMB, why: "priceChanged"}, offers: [{...BOMB, price: {coins: 60}}],
        })
    })

    it("says too few coins when the server's balance is under the price", async () => {
        const backend = shop({buys: refused, balance: 30})
        useCoins.setState({balance: 120})

        await buy(backend, BOMB)

        expect(useCoins.getState()).toMatchObject({balance: 30, refused: {offer: BOMB, why: "tooFew"}})
    })

    it("says the kind is not unlocked when the offer is on sale and the coins are there", async () => {
        const backend = shop({buys: refused, balance: 120})
        useCoins.setState({balance: 120})

        await buy(backend, BOMB)

        expect(useCoins.getState()).toMatchObject({balance: 120, refused: {offer: BOMB, why: "locked"}})
    })

    it("puts the price back when the call fails, and reads nothing to say why", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        const backend = shop({buys: async () => {
            throw new Error("offline")
        }})
        useCoins.setState({balance: 120})

        await buy(backend, BOMB)

        expect(useCoins.getState()).toMatchObject({balance: 120, refused: {offer: BOMB, why: "failed"}})
        expect(backend.readBalance).not.toHaveBeenCalled()
        vi.mocked(console.error).mockRestore()
    })

    it("clears the last refusal on the next purchase", async () => {
        useCoins.setState({balance: 120, refused: {offer: BOMB, why: "tooFew"}})

        await buy(shop(), OFFERS[0])

        expect(useCoins.getState().refused).toBeUndefined()
    })
})

describe("readOffers", () => {
    it("reads the offers once", async () => {
        const backend = shop()

        await readOffers(backend)
        await readOffers(backend)

        expect(useCoins.getState().offers).toEqual(OFFERS)
        expect(backend.readOffers).toHaveBeenCalledTimes(1)
    })
})
