import {create} from "zustand"
import {Announcement, announced, announcementKeyOf, closesInEveryTab, withdrawn} from "../../domain/announcements.ts"

type AnnouncementsStore = {
    queue: readonly Announcement[]
    dismissed?: Announcement
    closedElsewhere: ReadonlySet<string>
    holds: ReadonlySet<string>
    announce: (announcement: Announcement) => void
    hold: (key: string) => void
    release: (key: string) => void
    dismiss: () => void
    closeElsewhere: (key: string) => void
}

export const useAnnouncements = create<AnnouncementsStore>()((set) => ({
    queue: [],
    closedElsewhere: new Set(),
    holds: new Set(),
    announce: (announcement) => set((state) => {
        if (closesInEveryTab(announcement) && state.closedElsewhere.has(announcementKeyOf(announcement))) return state
        const queue = announced(state.queue, announcement)
        return queue === state.queue ? state : {queue}
    }),
    hold: (key) => set((state) => state.holds.has(key) ? state : {holds: new Set(state.holds).add(key)}),
    release: (key) => set((state) => {
        if (!state.holds.has(key)) return state
        const holds = new Set(state.holds)
        holds.delete(key)
        return {holds}
    }),
    dismiss: () => set(({queue}) => ({queue: queue.slice(1), dismissed: queue[0]})),
    closeElsewhere: (key) => set((state) => ({
        queue: withdrawn(state.queue, key),
        closedElsewhere: new Set(state.closedElsewhere).add(key),
    })),
}))
