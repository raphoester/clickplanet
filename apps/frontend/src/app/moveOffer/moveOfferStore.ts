import {create} from "zustand"
import type {MoveOfferSource, MoveStatus} from "../../backends/backend.ts"
import {stands} from "../../domain/standing.ts"
import {flagCatalog, knowsFlag} from "../flags/flagsStore.ts"
import {useStanding} from "../knockout/standingStore.ts"

type Prompt = {countryId: string, seasonId: string, acquired: boolean, tiles?: number}

type MoveOfferStore = {
    status?: MoveStatus
    offer?: Prompt
    confirming: boolean
    sending: boolean
    failed: boolean
    serve: (source: MoveOfferSource | undefined) => void
    refresh: () => Promise<MoveStatus | undefined>
    receive: (status: MoveStatus | undefined) => void
    choose: (countryId: string) => void
    review: () => void
    dismiss: () => void
    confirm: () => Promise<void>
}

const CLOSED = {offer: undefined, confirming: false, sending: false, failed: false}

// A deadline can pass in transit or while a background tab's timers are suspended.
function fresh(status: MoveStatus | undefined, now: number): MoveStatus | undefined {
    if (status?.state !== "available" && status?.state !== "empty") return status
    if (status.state === "available" && (!status.seasonId || status.tiles <= 0)) return undefined
    if (status.closesAt !== undefined && status.closesAt <= now) return undefined
    if (status.roundEndsAt !== undefined && status.roundEndsAt <= now) return undefined
    return status
}

function promptFor(status: MoveStatus | undefined, countryId: string | undefined, acquired: boolean): Prompt | undefined {
    if (status?.state !== "available" || !countryId || countryId === status.allHeldFor) return
    if (!flagCatalog().playable(countryId) || !stands(useStanding.getState().standing, countryId)) return
    // The total held is the number changing only when every tile belongs to another flag.
    const tiles = status.allHeldFor ? status.tiles : undefined
    return {countryId, seasonId: status.seasonId, acquired, tiles}
}

export const useMoveOffer = create<MoveOfferStore>()((set, get) => {
    let source: MoveOfferSource | undefined
    let timer: ReturnType<typeof setTimeout> | undefined
    let rechecked = false
    let attempt = 0

    // Keep the next clock even if this reply arrived too late to show. Ask at most once
    // for a missed deadline, including when a skewed clock gets the same answer again.
    const schedule = (status: MoveStatus | undefined, now: number) => {
        clearTimeout(timer)
        if (!source || !status || status.state === "used") return
        const {state, changeableAt, closesAt, roundEndsAt} = status
        const past = (at?: number) => at !== undefined && at <= now
        const missed = past(roundEndsAt) || (state === "paused" ? past(changeableAt) : past(closesAt))
        if (!missed) rechecked = false
        const future = [changeableAt, closesAt, roundEndsAt]
            .filter((at): at is number => at !== undefined && at > now)
        const at = missed && !rechecked ? now : Math.min(...future)
        if (!Number.isFinite(at)) return
        const wake = () => {
            const now = Date.now()
            if (at > now) {
                timer = setTimeout(wake, Math.min(at - now, 2 ** 31 - 1))
                return
            }
            rechecked = true
            schedule(status, now)
            if (!fresh(status, now)) set({...CLOSED, status: undefined})
            void get().refresh()
        }
        timer = setTimeout(wake, Math.min(at - now, 2 ** 31 - 1))
    }

    const currentStatus = () => {
        const {status} = get()
        const current = fresh(status, Date.now())
        if (status && !current) set({...CLOSED, status: undefined})
        return current
    }

    return {
        ...CLOSED,
        serve: (served) => {
            clearTimeout(timer)
            rechecked = false
            source = served
            set({...CLOSED, status: undefined})
        },
        refresh: async () => {
            const from = source
            const status = await from?.getMoveStatus()
            return from === source ? fresh(status, Date.now()) : undefined
        },
        receive: (answer) => {
            const now = Date.now()
            schedule(answer, now)
            const status = fresh(answer, now)
            const previous = get().offer
            if (status?.state !== "available") return set({...CLOSED, status})
            const manual = previous && !previous.acquired && previous.seasonId === status.seasonId
            const countryId = manual ? previous.countryId : status.offer?.countryId
            if (countryId && !manual) knowsFlag(countryId)
            const offer = promptFor(status, countryId, !manual)
            if (offer && previous?.countryId === offer.countryId && previous.seasonId === offer.seasonId) set({status, offer})
            else set({...CLOSED, status, offer})
        },
        choose: (countryId) => {
            const offer = promptFor(currentStatus(), countryId, false)
            if (offer && !get().sending) set({...CLOSED, offer, confirming: true})
        },
        review: () => {
            if (currentStatus() && get().offer) set({confirming: true, failed: false})
        },
        dismiss: () => {
            const {offer, sending} = get()
            if (sending) return
            set(CLOSED)
            if (offer?.acquired) {
                void source?.keepTiles(offer.countryId).catch((e) => console.error("could not dismiss the move prompt", e))
            }
        },
        confirm: async () => {
            const {offer, confirming, sending} = get()
            if (!offer || !confirming || sending || !source) return
            if (!promptFor(currentStatus(), offer.countryId, offer.acquired)) return set(CLOSED)
            const sent = ++attempt
            set({sending: true, failed: false})
            const current = () => sent === attempt && get().sending
            try {
                await source.moveTiles(offer.countryId, offer.seasonId)
                if (current()) set(CLOSED)
            } catch (e) {
                if (!current()) return
                console.error("could not move the tiles", e)
                set({sending: false, failed: true})
            }
        },
    }
})
