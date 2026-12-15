import type {ComponentType} from "react"
import {create} from "zustand"
import type {BoardGround, ClashStage} from "../viewer/globe.ts"
import type {Payoff} from "../viewer/clashPayoff.ts"
import type {ClashPinSpot} from "../viewer/clashPins.ts"
import {translator} from "../../i18n/page.ts"
import {COMPACT} from "../compact.ts"
import {useScreen} from "../hud/screenStore.ts"

// What the main page knows of the clashes, which load lazily: whether they play, the board's ground to name a region,
// whether the player sits in one, and the clash a chat line asked to open.
type ClashDoor = {
    on: boolean
    ground: () => BoardGround | undefined
    seated: boolean
    shown: string | undefined
    serve: (on: boolean, ground: () => BoardGround | undefined) => void
    seat: (seated: boolean) => void
    // Opens the clashes' place: a sheet on a phone, the menu's place on a desktop.
    show: (clashId?: string) => void
    // The clash's part of the plane match's end card, and what closing the card closes: set once the clashes load.
    // The clash being opened, while its form shows.
    draft: Draft | undefined
    draw: (draft: Draft | undefined) => void
    matchEnd: MatchEnd | undefined
    endMatchesWith: (end: MatchEnd | undefined) => void
    // The clash the globe shows, from the form to the result (ClashesRuntime's), and the player's own bet as the picker
    // chooses it, before it is sent.
    stage: ClashStage | undefined
    setStage: (stage: ClashStage | undefined) => void
    preview: BetPreview | undefined
    previewBet: (preview: BetPreview | undefined) => void
    // A bet picker shows: on a phone it needs the whole sheet, so the room is no stage meanwhile.
    picking: boolean
    pick: (picking: boolean) => void
    // The end the globe is asked to play once the player is done with the result: `asked` tells two ends apart.
    payoff: (Payoff & {asked: number}) | undefined
    payOff: (payoff: Payoff) => void
    // A player's stake the globe is asked to show, as a tap on its seat asks: `asked` tells two taps apart.
    peek: {accountId: string, asked: number} | undefined
    peekAt: (accountId: string) => void
    // The clash whose match the player watches, and whether its match has started: a clash's match bears its id.
    watching: Watching | undefined
    watch: (watching: Watching | undefined) => void
    // Every clash's pin on the map, each drawn by the clashes in its own element: the globe stands it on its tile.
    pins: readonly ClashPinSpot[]
    setPins: (pins: readonly ClashPinSpot[]) => void
}

export type Watching = {clashId: string, live: boolean}

export type BetPreview = {epicentre: number, tiles: readonly number[]}

// close answers whether the clash's end was seen there.
export type Draft = {province?: number, seats: number, count: number}

// title, when set, says the match's end card in place of its won or lost: the clash was called off after its match.
// Watched is the clash's land on a watcher's end card.
export type MatchEnd = {Stakes: ComponentType, Watched: ComponentType<{clashId: string}>, close: () => boolean, title?: string}

export const useClashDoor = create<ClashDoor>()((set) => ({
    on: false,
    ground: () => undefined,
    seated: false,
    shown: undefined,
    serve: (on, ground) => set({on, ground}),
    seat: (seated) => set({seated}),
    draft: undefined,
    draw: (draft) => set({draft}),
    matchEnd: undefined,
    endMatchesWith: (matchEnd) => set({matchEnd}),
    stage: undefined,
    setStage: (stage) => set({stage}),
    preview: undefined,
    previewBet: (preview) => set({preview}),
    picking: false,
    pick: (picking) => set({picking}),
    payoff: undefined,
    // The end plays on the whole map: the clashes' place steps aside.
    payOff: (payoff) => {
        set(({payoff: was}) => ({payoff: {...payoff, asked: (was?.asked ?? 0) + 1}}))
        stepAside()
    },
    peek: undefined,
    peekAt: (accountId) => set(({peek}) => ({peek: {accountId, asked: (peek?.asked ?? 0) + 1}})),
    watching: undefined,
    // A watch plays on the whole screen, its card over the map: the clashes' place steps aside.
    watch: (watching) => {
        set({watching})
        if (watching) stepAside()
    },
    pins: [],
    setPins: (pins) => set({pins}),
    show: (shown) => {
        set({shown})
        const screen = useScreen.getState()
        if (window.matchMedia?.(COMPACT).matches) {
            screen.openSheet("clashes")
            return
        }
        screen.setMenuTab("clashes")
        screen.setMenuOpen(true)
    },
}))

// The clashes' place leaves the map: the phone's sheet closes, as the desktop's panel.
function stepAside() {
    const screen = useScreen.getState()
    if (window.matchMedia?.(COMPACT).matches) screen.closeSheet()
    else screen.setMenuOpen(false)
}

// Whether the player looks at the clashes' place now.
export function lookingAtClashes(compact: boolean): (screen: ReturnType<typeof useScreen.getState>) => boolean {
    return (screen) => compact ? screen.sheet === "clashes" : screen.menuTab === "clashes" && screen.menuOpen !== false
}

// A region's name, as the province names it on the board the page draws: none for a province of another board, whose
// names the page did not read, nor before the names are read.
export function regionName(ground: BoardGround | undefined, board: string, province: number): string | undefined {
    if (ground && ground.board !== board) return undefined
    const landmass = ground?.provinceLandmass[province] ?? 0
    return translator().province(province, landmass, ground?.landmassCodes[landmass] || undefined) || undefined
}
