import {useEffect} from "react"
import {ArenaFinishSource} from "../../backends/backend.ts"
import {useSchedule} from "./scheduleStore.ts"

export function useArenaFinishes(source: ArenaFinishSource): void {
    const hearFinish = useSchedule((schedule) => schedule.hearFinish)
    useEffect(() => source.listenForArenaFinishes(hearFinish), [source, hearFinish])
}
