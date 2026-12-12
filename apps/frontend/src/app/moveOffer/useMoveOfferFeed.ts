import {useEffect, useRef} from "react"
import type {MoveOfferSource} from "../../backends/backend.ts"
import {stands} from "../../domain/standing.ts"
import {useSchedule} from "../battle/scheduleStore.ts"
import {useFlags} from "../flags/flagsStore.ts"
import {useStanding} from "../knockout/standingStore.ts"
import {useMoveOffer} from "./moveOfferStore.ts"

export function useMoveOfferFeed(source: MoveOfferSource): void {
    const dayEndsAt = useSchedule(store => store.seasons.today?.endsAt)
    const season = useSchedule(store => store.seasons.current?.bookId)
    const settled = useSchedule(store => store.closed)
    const previousSeason = useRef(season)

    useEffect(() => {
        const {serve, receive} = useMoveOffer.getState()
        serve(source)
        let listening = true
        const stop = source.listenForMoveStatus(status => {
            if (listening) receive(status)
        })
        // A flag can close or drop out independently of the move stream. Recheck only
        // on a change for this destination, including a new flag reaching the catalog.
        const reconsider = (changed: (countryId: string) => boolean) => {
            const {status, offer} = useMoveOffer.getState()
            const countryId = offer?.countryId ?? status?.offer?.countryId
            if (status?.state !== "available" || !countryId || !changed(countryId)) return
            if (offer) receive(status)
            void source.getMoveStatus()
        }
        const stopFlags = useFlags.subscribe(({catalog}, was) => {
            reconsider(code => catalog.playable(code) !== was.catalog.playable(code))
        })
        const stopStanding = useStanding.subscribe(({standing}, was) => {
            reconsider(code => stands(standing, code) !== stands(was.standing, code))
        })
        return () => {
            listening = false
            stopFlags()
            stopStanding()
            stop()
            serve(undefined)
        }
    }, [source])

    useEffect(() => {
        if (season || previousSeason.current || dayEndsAt || settled) void source.getMoveStatus()
        previousSeason.current = season
    }, [dayEndsAt, season, settled, source])
}
