import {useEffect} from "react"
import type {MoveOfferSource} from "../../backends/backend.ts"
import {useMoveOffer} from "./moveOfferStore.ts"

export function useMoveOfferFeed(source: MoveOfferSource): void {
    useEffect(() => {
        useMoveOffer.getState().serve(source)
        const stop = source.listenForMoveOffer((offer) => useMoveOffer.getState().offered(offer))
        return () => {
            stop()
            useMoveOffer.getState().serve(undefined)
        }
    }, [source])
}
