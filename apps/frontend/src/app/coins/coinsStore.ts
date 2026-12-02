import {useEffect, useState} from "react"
import {create} from "zustand"
import {CoinRates, CoinsRead, CoinsReader} from "../../backends/coins.ts"
import {coinsPaid} from "../../domain/coins.ts"
import {newlyPaid} from "../../domain/missions.ts"
import {useMissions} from "../missions/missionsStore.ts"
import {usePageVisible} from "../usePageVisible.ts"

// What GetBalance answered a signed-in player, for the dock's chip and each mission's coins. None for a guest.
type CoinsStore = {
    balance?: number
    rates: CoinRates
    // `since` is the count of earnings when the read was sent.
    read: (read: CoinsRead, since: number) => void
    earn: (coins: number) => void
    forget: () => void
}

const NO_RATES: CoinRates = {}

// Missions paid on the page before the server credits them: the read is put off this long after the last.
export const COINS_READ_AGAIN_MS = 3_000

// Bookkeeping, not state: a read sent before coins were earned on the page would take them back off.
let earnings = 0

export function earningsSoFar(): number {
    return earnings
}

export const useCoins = create<CoinsStore>()((set) => ({
    rates: NO_RATES,
    read: (read, since) => set(since === earnings
        ? {balance: read.balance, rates: read.missionRates}
        : {rates: read.missionRates}),
    earn: (coins) => {
        if (coins <= 0) return
        earnings++
        set((state) => state.balance === undefined ? state : {balance: state.balance + coins})
    },
    forget: () => set({balance: undefined, rates: NO_RATES}),
}))

export type CoinsCaller = {
    accountId: string | undefined
    linked: boolean
}

// Signed in alone: a GetBalance read at load, on a change of account and when the page comes back. The missions paid
// add their coins at once, and the balance is read again a moment later, for the server's number.
export function useCoinsFeed(reader: CoinsReader, {accountId, linked}: CoinsCaller): void {
    const [again, setAgain] = useState(0)
    const visible = usePageVisible()

    useEffect(() => {
        if (!linked || !visible) return
        let stale = false
        const since = earningsSoFar()
        reader.readBalance().then(
            (read) => {
                if (!stale && read) useCoins.getState().read(read, since)
            },
            (e) => console.error("Could not read the coins", e),
        )
        return () => {
            stale = true
        }
    }, [reader, accountId, linked, visible, again])

    useEffect(() => {
        if (!linked) return
        let later: ReturnType<typeof setTimeout> | undefined
        const stop = useMissions.subscribe(({state}, before) => {
            if (state.kind !== "ready" || before.state.kind !== "ready") return
            const paid = newlyPaid(before.state.day.missions, state.day.missions)
            if (paid.length === 0) return

            useCoins.getState().earn(coinsPaid(paid, useCoins.getState().rates))
            clearTimeout(later)
            later = setTimeout(() => setAgain((n) => n + 1), COINS_READ_AGAIN_MS)
        })
        return () => {
            stop()
            clearTimeout(later)
        }
    }, [accountId, linked])

    useEffect(() => () => useCoins.getState().forget(), [accountId, linked])
}
