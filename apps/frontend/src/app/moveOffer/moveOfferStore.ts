import {create} from "zustand"
import type {MoveOffer, MoveOfferSource} from "../../backends/backend.ts"

export type MoveAnswer = "move" | "keep"

type MoveOfferStore = {
    offer?: MoveOffer
    // The answer picked, asked once more before it is sent.
    confirming?: MoveAnswer
    sending: boolean
    failed: boolean
    serve: (source: MoveOfferSource | undefined) => void
    offered: (offer: MoveOffer | undefined) => void
    pick: (answer: MoveAnswer) => void
    back: () => void
    confirm: () => Promise<void>
}

const NONE = {offer: undefined, confirming: undefined, sending: false, failed: false}

export const useMoveOffer = create<MoveOfferStore>()((set, get) => {
    let source: MoveOfferSource | undefined

    return {
        ...NONE,
        serve: (served) => {
            source = served
            if (!served) set(NONE)
        },
        offered: (offer) => {
            if (!offer) set(NONE)
            else if (offer.countryId !== get().offer?.countryId) set({...NONE, offer})
            else set({offer})
        },
        pick: (answer) => set({confirming: answer, failed: false}),
        back: () => {
            if (!get().sending) set({confirming: undefined, failed: false})
        },
        // The answer's end, here or on another page, comes back as no offer.
        confirm: async () => {
            const {offer, confirming, sending} = get()
            if (!offer || !confirming || sending || !source) return
            set({sending: true, failed: false})
            try {
                await (confirming === "move" ? source.moveTiles(offer.countryId) : source.keepTiles(offer.countryId))
            } catch (e) {
                console.error("could not answer the move offer", e)
                set({failed: true})
            } finally {
                set({sending: false})
            }
        },
    }
})
