import {useEffect, useRef} from "react"
import type {MoveOfferSource} from "../../backends/backend.ts"
import {useSchedule} from "../battle/scheduleStore.ts"
import {useFlags} from "../flags/flagsStore.ts"
import {useMoveOffer} from "./moveOfferStore.ts"

export function useMoveOfferFeed(source: MoveOfferSource): void {
    const status = useMoveOffer(store => store.status)
    const dayEndsAt = useSchedule(store => store.seasons.today?.endsAt)
    const season = useSchedule(store => store.seasons.current?.bookId)
    const settled = useSchedule(store => store.closed)
    const previousSeason = useRef(season)
    const offered = useMoveOffer(store => store.offer?.countryId)
    const closed = useFlags(store => offered !== undefined && store.catalog.closedFlag(offered))

    useEffect(() => {
        const {serve, receive} = useMoveOffer.getState()
        serve(source)
        const stop = source.listenForMoveStatus(receive)
        return () => {
            stop()
            serve(undefined)
        }
    }, [source])

    useEffect(() => {
        if (closed || season || previousSeason.current || dayEndsAt || settled) void source.getMoveStatus()
        previousSeason.current = season
    }, [closed, dayEndsAt, season, settled, source])

    // Only the server decides. Its timestamps tell us when to ask again.
    useEffect(() => {
        if (!status || status.state === "used") return
        const now = Date.now()
        const times = [status.changeableAt, status.closesAt, status.roundEndsAt]
            .filter((at): at is number => at !== undefined && at > now)
        if (!times.length) return
        const timer = setTimeout(() => void source.getMoveStatus(), Math.min(...times) - now + 100)
        return () => clearTimeout(timer)
    }, [source, status])
}
