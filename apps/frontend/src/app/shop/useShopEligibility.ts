import {useEffect, useRef} from "react"
import type {ListenForClicks} from "../clicks/acceptedClicks.ts"
import {trackShop} from "./journey.ts"
import {hasFlagOffers} from "./flagOffers.ts"

// The first accepted take with an offer on this page. The shop deduplicates across tabs, reloads and account changes.
export function useShopEligibility(listen: ListenForClicks, accountId: string | undefined) {
    const last = useRef<{day: number, accountId?: string}>()
    useEffect(() => listen(({took}) => {
        if (!took || !hasFlagOffers()) return
        const day = Math.floor(Date.now() / 86_400_000)
        if (last.current?.day === day && last.current.accountId === accountId) return
        last.current = {day, accountId}
        trackShop("eligible")
    }), [listen, accountId])
}
