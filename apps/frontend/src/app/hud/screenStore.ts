import {create} from "zustand"

export type MenuTab = "board" | "missions" | "lobbies" | "share" | "settings"

export type SheetName = MenuTab | "chat" | "you" | "season" | "battle" | "clicks"

export type PopoverName = "season" | "battle" | "clicks" | "bonuses"

export const MENU_OPEN_KEY = "clickplanet-menu-open"

export const CHAT_OPEN_KEY = "clickplanet-chat-open"

type ScreenStore = {
    sheet?: SheetName
    tabTransition?: "open" | "switch"
    menuTab: MenuTab
    popovers: Readonly<Record<PopoverName, boolean>>
    // The desktop menu's panel and the chat as the player last left them; unset until the player opens or folds one.
    menuOpen?: boolean
    chatOpen?: boolean
    openSheet: (sheet: SheetName) => void
    toggleSheet: (sheet: SheetName) => void
    closeSheet: () => void
    setMenuTab: (menuTab: MenuTab) => void
    setMenuOpen: (open: boolean) => void
    setChatOpen: (open: boolean) => void
    togglePopover: (popover: PopoverName) => void
    closePopover: (popover: PopoverName) => void
    closeAll: () => void
}

const NO_POPOVER = {season: false, battle: false, clicks: false, bonuses: false}

// The dock's two popovers open from the same bar, one over the other.
const OVER_THE_DOCK: readonly PopoverName[] = ["clicks", "bonuses"]

export function storedOpen(key: string, storage: () => Pick<Storage, "getItem"> = () => window.localStorage): boolean | undefined {
    try {
        const stored = storage().getItem(key)
        return stored === null ? undefined : stored !== "false"
    } catch {
        return undefined
    }
}

function keepOpen(key: string, open: boolean | undefined) {
    if (open === undefined) return
    try {
        window.localStorage.setItem(key, String(open))
    } catch {
        // A browser that keeps nothing keeps the choice for this visit only.
    }
}

const isTab = (name?: SheetName) => name !== undefined && name !== "season" && name !== "battle" && name !== "clicks"

// Each place mounts its own sheet. Only the first one slides into view.
function showSheet({sheet: previous, popovers}: ScreenStore, sheet: SheetName): Partial<ScreenStore> {
    return {
        sheet,
        tabTransition: isTab(sheet) ? (isTab(previous) ? "switch" : "open") : undefined,
        popovers: {...popovers, bonuses: false},
    }
}

const CLOSED = {sheet: undefined, tabTransition: undefined}

export const useScreen = create<ScreenStore>()((set) => ({
    sheet: undefined,
    menuTab: "board",
    popovers: NO_POPOVER,
    menuOpen: storedOpen(MENU_OPEN_KEY),
    chatOpen: storedOpen(CHAT_OPEN_KEY),
    openSheet: (sheet) => set((state) => showSheet(state, sheet)),
    toggleSheet: (sheet) => set((state) => state.sheet === sheet ? CLOSED : showSheet(state, sheet)),
    closeSheet: () => set(CLOSED),
    setMenuTab: (menuTab) => set({menuTab}),
    setMenuOpen: (menuOpen) => set({menuOpen}),
    setChatOpen: (chatOpen) => set({chatOpen}),
    togglePopover: (popover) => set(({popovers}) => {
        const shut = OVER_THE_DOCK.includes(popover) ? Object.fromEntries(OVER_THE_DOCK.map((other) => [other, false])) : {}
        return {popovers: {...popovers, ...shut, [popover]: !popovers[popover]}}
    }),
    closePopover: (popover) => set(({popovers}) => ({popovers: {...popovers, [popover]: false}})),
    closeAll: () => set({...CLOSED, popovers: NO_POPOVER}),
}))

useScreen.subscribe(({menuOpen, chatOpen}, was) => {
    if (menuOpen !== was.menuOpen) keepOpen(MENU_OPEN_KEY, menuOpen)
    if (chatOpen !== was.chatOpen) keepOpen(CHAT_OPEN_KEY, chatOpen)
})
