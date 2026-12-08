import {create} from "zustand"
import {Announcement, announced, announcementKeyOf, closesInEveryTab, withdrawn} from "../../domain/announcements.ts"

type AnnouncementsStore = {
    queue: readonly Announcement[]
    dismissed?: Announcement
    closedElsewhere: ReadonlySet<string>
    announce: (announcement: Announcement) => void
    dismiss: () => void
    closeElsewhere: (key: string) => void
}

export const useAnnouncements = create<AnnouncementsStore>()((set) => ({
    queue: [],
    closedElsewhere: new Set(),
    announce: (announcement) => set((state) => {
        if (closesInEveryTab(announcement) && state.closedElsewhere.has(announcementKeyOf(announcement))) return state
        const queue = announced(state.queue, announcement)
        return queue === state.queue ? state : {queue}
    }),
    dismiss: () => set(({queue}) => ({queue: queue.slice(1), dismissed: queue[0]})),
    closeElsewhere: (key) => set((state) => ({
        queue: withdrawn(state.queue, key),
        closedElsewhere: new Set(state.closedElsewhere).add(key),
    })),
}))
