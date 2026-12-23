import {useEffect, useRef, useState} from "react"
import {MissionsBackend} from "../../backends/missions.ts"
import {ListenForClicks} from "../clicks/acceptedClicks.ts"
import {useReadsAfterClicks} from "../clicks/useAcceptedClicks.ts"
import {NO_MISSIONS, useMissions} from "./missionsStore.ts"

export function useMissionsFeed(
    backend: MissionsBackend,
    account: string | undefined,
    pledged: string | undefined,
    listenForClicks: ListenForClicks | undefined,
    asleep = false,
    disabled = false,
): void {
    const [read, setRead] = useState(0)
    const streamed = useRef(0)
    const reads = useReadsAfterClicks(disabled ? undefined : listenForClicks)
    const nextAt = useMissions((missions) => missions.state.kind === "ready" ? missions.state.day.nextAt : undefined)

    useEffect(() => {
        if (disabled) {
            useMissions.setState(NO_MISSIONS)
            return
        }
        if (asleep) return
        let stale = false
        // A day the stream sent during the read is newer: the read could put a paid mission back to unpaid.
        const before = streamed.current
        backend.missions().then(
            (day) => {
                if (!stale && streamed.current === before) useMissions.getState().hear(day)
            },
            (e) => {
                console.error("Could not read the missions", e)
                if (!stale) useMissions.getState().fail()
            },
        )
        return () => {
            stale = true
        }
    }, [backend, account, pledged, read, reads, asleep, disabled])

    useEffect(() => {
        if (asleep || disabled || !account) return
        let stale = false
        const stop = backend.follow((day) => {
            if (stale) return
            streamed.current++
            useMissions.getState().hear(day)
        })
        return () => {
            stale = true
            stop()
        }
    }, [backend, account, asleep, disabled])

    // Once the account may finish missions again, the next ones are drawn at a read.
    useEffect(() => {
        if (asleep || disabled || nextAt === undefined) return
        const turn = setTimeout(() => setRead((n) => n + 1), Math.max(0, nextAt - Date.now()) + 1000)
        return () => clearTimeout(turn)
    }, [nextAt, asleep, disabled])

    useEffect(() => () => useMissions.setState(NO_MISSIONS), [])
}
