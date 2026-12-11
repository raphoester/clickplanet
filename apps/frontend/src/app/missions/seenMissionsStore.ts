import {create} from "zustand"
import {Mission} from "../../backends/missions.ts"
import {newlySeen, SeenMissions, seenMissionsOf} from "../../domain/missions.ts"
import {useGuides} from "../guides/guidesStore.ts"

type SeenMissionsStore = {
    // None until the account's marks are known: the badge counts nothing new before.
    seen: SeenMissions | undefined
    markSeen: (missions: readonly Mission[]) => void
}

const seenOf = ({known, marks}: ReturnType<typeof useGuides.getState>) => known ? seenMissionsOf(marks) : undefined

export const useSeenMissions = create<SeenMissionsStore>()((_, get) => ({
    seen: seenOf(useGuides.getState()),
    markSeen: (missions) => {
        const seen = get().seen
        if (seen === undefined) return
        const {mark} = useGuides.getState()
        for (const key of newlySeen(missions, seen)) mark("mission", key)
    },
}))

useGuides.subscribe((guides, before) => {
    if (guides.known !== before.known || guides.marks !== before.marks) useSeenMissions.setState({seen: seenOf(guides)})
})
