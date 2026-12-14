import type {ComponentType} from "react"
import {create} from "zustand"
import type {BoardGround, ClashStage} from "../viewer/globe.ts"
import {translator} from "../../i18n/page.ts"
import {COMPACT} from "../compact.ts"
import {useScreen} from "../hud/screenStore.ts"

// What the main page knows of the lobbies, which load lazily: whether they play, the board's ground to name a region,
// whether the player sits in one, and the lobby a chat line asked to open.
type LobbyDoor = {
    on: boolean
    ground: () => BoardGround | undefined
    seated: boolean
    shown: string | undefined
    serve: (on: boolean, ground: () => BoardGround | undefined) => void
    seat: (seated: boolean) => void
    // Opens the lobbies' place: a sheet on a phone, the menu's place on a desktop.
    show: (lobbyId?: string) => void
    // The lobby's part of the plane battle's end card, and what closing the card closes: set once the lobbies load.
    // The battle being opened, while its form shows.
    draft: Draft | undefined
    draw: (draft: Draft | undefined) => void
    battleEnd: BattleEnd | undefined
    endBattlesWith: (end: BattleEnd | undefined) => void
    // The clash the globe shows, from the form to the result (LobbiesRuntime's), and the player's own bet as the picker
    // chooses it, before it is sent.
    stage: ClashStage | undefined
    setStage: (stage: ClashStage | undefined) => void
    preview: BetPreview | undefined
    previewBet: (preview: BetPreview | undefined) => void
}

export type BetPreview = {epicentre: number, tiles: readonly number[]}

// close answers whether the lobby's end was seen there.
export type Draft = {province?: number, seats: number, count: number}

export type BattleEnd = {Stakes: ComponentType, close: () => boolean}

export const useLobbyDoor = create<LobbyDoor>()((set) => ({
    on: false,
    ground: () => undefined,
    seated: false,
    shown: undefined,
    serve: (on, ground) => set({on, ground}),
    seat: (seated) => set({seated}),
    draft: undefined,
    draw: (draft) => set({draft}),
    battleEnd: undefined,
    endBattlesWith: (battleEnd) => set({battleEnd}),
    stage: undefined,
    setStage: (stage) => set({stage}),
    preview: undefined,
    previewBet: (preview) => set({preview}),
    show: (shown) => {
        set({shown})
        const screen = useScreen.getState()
        if (window.matchMedia?.(COMPACT).matches) {
            screen.openSheet("lobbies")
            return
        }
        screen.setMenuTab("lobbies")
        screen.setMenuOpen(true)
    },
}))

// Whether the player looks at the lobbies' place now.
export function lookingAtLobbies(compact: boolean): (screen: ReturnType<typeof useScreen.getState>) => boolean {
    return (screen) => compact ? screen.sheet === "lobbies" : screen.menuTab === "lobbies" && screen.menuOpen !== false
}

// A region's name, as the province names it on the board the page draws: none for a province of another board, whose
// names the page did not read, nor before the names are read.
export function regionName(ground: BoardGround | undefined, board: string, province: number): string | undefined {
    if (ground && ground.board !== board) return undefined
    const landmass = ground?.provinceLandmass[province] ?? 0
    return translator().province(province, landmass, ground?.landmassCodes[landmass] || undefined) || undefined
}
