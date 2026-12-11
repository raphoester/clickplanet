import {create} from "zustand"
import {Guide, Mark} from "../../backends/guides.ts"
import {KeptGuides, keptGuidesOf, keptGuidesText, Marks, NO_MARKS, validKey, withMarks} from "../../domain/guides.ts"
import {legacyMarks, LEGACY_KEYS} from "./legacyMarks.ts"

export const GUIDES_STORAGE_KEY = "clickplanet-guides"

type GuidesStore = {
    // Whether the marks are the account's: until then a guide shows nothing, so none shows again to a returning player.
    known: boolean
    marks: Marks
    // Marks the server has not taken yet: made before the page had an account, or not sent yet.
    unsent: readonly Mark[]
    mark: (guide: Guide, key: string, at?: number) => void
    // What the feed sent and read. No read: the page has no account, and its marks are its own.
    learn: (sent: readonly Mark[], read: readonly Mark[] | undefined) => void
}

function readKept(): KeptGuides {
    try {
        const kept = keptGuidesOf(window.localStorage.getItem(GUIDES_STORAGE_KEY))
        const legacy = legacyMarks((key) => window.localStorage.getItem(key), Date.now())
        if (legacy.length === 0) return kept
        const moved = {marks: withMarks(kept.marks, legacy), unsent: [...kept.unsent, ...legacy]}
        window.localStorage.setItem(GUIDES_STORAGE_KEY, keptGuidesText(moved))
        for (const key of LEGACY_KEYS) window.localStorage.removeItem(key)
        return moved
    } catch {
        return {marks: NO_MARKS, unsent: []}
    }
}

const kept = readKept()

export const useGuides = create<GuidesStore>()((set) => ({
    known: false,
    marks: kept.marks,
    unsent: kept.unsent,
    mark: (guide, key, at = Date.now()) => {
        if (!validKey(key)) {
            console.error(`a guide's key is 1 to 200 bytes: ${guide} not marked`)
            return
        }
        const made = {guide, key, at}
        set(({marks, unsent}) => ({marks: withMarks(marks, [made]), unsent: [...unsent, made]}))
    },
    learn: (sent, read) => set(({marks, unsent}) => ({
        known: true,
        marks: read ? withMarks(marks, read) : marks,
        unsent: sent.length === 0 ? unsent : unsent.filter((mark) => !sent.includes(mark)),
    })),
}))

useGuides.subscribe(({marks, unsent}, before) => {
    if (marks === before.marks && unsent === before.unsent) return
    try {
        window.localStorage.setItem(GUIDES_STORAGE_KEY, keptGuidesText({marks, unsent}))
    } catch {
        // A browser that keeps nothing has the account's marks once the page reads them.
    }
})
