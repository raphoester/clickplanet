import {create} from "zustand"
import type {MoveOffer, MoveOfferSource, MoveStatus} from "../../backends/backend.ts"

type Prompt = MoveOffer & {seasonId: string, acquired: boolean}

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

export const useMoveOffer = create<MoveOfferStore>()((set, get) => {
    let source: MoveOfferSource | undefined
    return {
        ...CLOSED,
        serve: (served) => {
            source = served
            set({...CLOSED, status: undefined})
        },
        refresh: async () => source?.getMoveStatus(),
        receive: (status) => {
            const previous = get().offer
            if (status?.state !== "available") return set({...CLOSED, status})
            const {seasonId, tiles, allHeldFor} = status
            const manual = previous && !previous.acquired && previous.seasonId === seasonId
            const countryId = manual ? previous.countryId : status.offer?.countryId
            if (!countryId || countryId === allHeldFor) return set({...CLOSED, status})
            const offer = {countryId, tiles, seasonId, acquired: !manual}
            if (previous?.countryId === countryId && previous.seasonId === seasonId) set({status, offer})
            else set({...CLOSED, status, offer})
        },
        choose: (countryId) => {
            const {status} = get()
            if (status?.state !== "available" || countryId === status.allHeldFor) return
            set({...CLOSED, offer: {countryId, seasonId: status.seasonId, tiles: status.tiles, acquired: false}, confirming: true})
        },
        review: () => set({confirming: true, failed: false}),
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
            set({sending: true, failed: false})
            const current = () => get().sending && get().offer?.seasonId === offer.seasonId && get().offer?.countryId === offer.countryId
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
