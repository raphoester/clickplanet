import {type ComponentType, useLayoutEffect} from "react"
import {useClashes} from "./clashesStore.ts"
import {create} from "zustand"
import type {BoardGround, ClashStage} from "../viewer/globe.ts"
import type {Payoff} from "../viewer/clashPayoff.ts"
import type {ClashPinSpot} from "../viewer/clashPins.ts"
import {translator} from "../../i18n/page.ts"
import {COMPACT} from "../compact.ts"
import {useScreen} from "../hud/screenStore.ts"
import {marked} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import type {ClashBetMode, ClashGame} from "../../backends/clashes.ts"
import type {Guide} from "../../backends/guides.ts"
import type {Turn} from "../../backends/turn.ts"
import {battleOf} from "../../domain/battle.ts"

export function pauseClashes(turn: Turn | undefined, frozen: boolean): boolean {
    return frozen || turn?.battleActive === true || battleOf(turn) !== undefined
}

// Unlike a brief pause during a Battle, losing stake rights closes the
// connection. No invitation, spectator view or bet survives a flag change.
export function useClashAccess(noStakes: boolean): boolean {
    useLayoutEffect(() => {
        if (!noStakes) return
        useClashDoor.setState(useClashDoor.getInitialState(), true)
        useClashes.setState(useClashes.getInitialState(), true)
        const screen = useScreen.getState()
        if (screen.sheet === "clashes") screen.closeSheet()
        if (screen.menuTab === "clashes") screen.setMenuTab("board")
    }, [noStakes])
    return !noStakes
}

type ClashDoor = {
    on: boolean
    ground: () => BoardGround | undefined
    seated: boolean
    shown: string | undefined
    serve: (on: boolean, ground: () => BoardGround | undefined) => void
    seat: (seated: boolean) => void
    show: (clashId?: string) => void
    draft: Draft | undefined
    draw: (draft: Draft | undefined) => void
    matchEnd: MatchEnd | undefined
    endMatchesWith: (end: MatchEnd | undefined) => void
    stage: ClashStage | undefined
    setStage: (stage: ClashStage | undefined) => void
    preview: BetPreview | undefined
    previewBet: (preview: BetPreview | undefined) => void
    picking: boolean
    pick: (picking: boolean) => void
    // asked tells two equal asks apart.
    payoff: (Payoff & {asked: number}) | undefined
    payOff: (payoff: Payoff) => void
    // asked tells two equal asks apart.
    peek: {accountId: string, asked: number} | undefined
    peekAt: (accountId: string) => void
    watching: Watching | undefined
    watch: (watching: Watching | undefined) => void
    pins: readonly ClashPinSpot[]
    setPins: (pins: readonly ClashPinSpot[]) => void
    modeCard: ModeCard | undefined
    // Kept here, not in the place: a phone turned sideways mounts the desktop menu's place instead of the sheet's.
    chatting: string | undefined
    chatIn: (clashId: string | undefined) => void
    reading: string | undefined
    readIn: (clashId: string | undefined) => void
    first: (door: ModeDoor, game: ClashGame, then: () => void) => void
    explain: (games: readonly ClashGame[]) => void
    closeModeCard: (carryOn: boolean) => void
}

export type ModeDoor = "place" | "pin"

export type ModeCard = {door: ModeDoor, game: ClashGame, games?: readonly ClashGame[], then?: () => void}

const MODE_CARD = "mode"

export type Watching = {clashId: string, live: boolean}

export type BetPreview = {epicentre: number, tiles: readonly number[]}

export type Draft = {province?: number, game?: ClashGame, seats: number, count: number, betMode?: ClashBetMode}

export type MatchEnd = {Stakes: ComponentType, Watched: ComponentType<{clashId: string}>, close: () => boolean, title?: string}

export const useClashDoor = create<ClashDoor>()((set, get) => ({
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
    payOff: (payoff) => {
        set(({payoff: was}) => ({payoff: {...payoff, asked: (was?.asked ?? 0) + 1}}))
        stepAside()
    },
    peek: undefined,
    peekAt: (accountId) => set(({peek}) => ({peek: {accountId, asked: (peek?.asked ?? 0) + 1}})),
    watching: undefined,
    watch: (watching) => {
        set({watching})
        if (watching) stepAside()
    },
    pins: [],
    setPins: (pins) => set({pins}),
    modeCard: undefined,
    chatting: undefined,
    chatIn: (chatting) => set({chatting}),
    reading: undefined,
    readIn: (reading) => set({reading}),
    first: (door, game, then) => {
        if (modeUnseen(game)) set({modeCard: {door, game, then}})
        else then()
    },
    explain: (games) => set({modeCard: {door: "place", game: games[0] ?? "plane", games}}),
    closeModeCard: (carryOn) => {
        const card = get().modeCard
        set({modeCard: undefined})
        if (card && modeUnseen(card.game)) useGuides.getState().mark(MODE_GUIDE[card.game], MODE_CARD)
        if (carryOn) card?.then?.()
    },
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

const MODE_GUIDE: Record<ClashGame, Guide> = {plane: "clash", loop: "loopClash", flag: "flagClash"}

function modeUnseen(game: ClashGame): boolean {
    const guides = useGuides.getState()
    return guides.known && !marked(guides.marks, MODE_GUIDE[game], MODE_CARD)
}

function stepAside() {
    const screen = useScreen.getState()
    if (window.matchMedia?.(COMPACT).matches) screen.closeSheet()
    else screen.setMenuOpen(false)
}

export function lookingAtClashes(compact: boolean): (screen: ReturnType<typeof useScreen.getState>) => boolean {
    return (screen) => compact ? screen.sheet === "clashes" : screen.menuTab === "clashes" && screen.menuOpen !== false
}

export function regionName(ground: BoardGround | undefined, board: string, province: number): string | undefined {
    if (ground && ground.board !== board) return undefined
    const landmass = ground?.provinceLandmass[province] ?? 0
    return translator().province(province, landmass, ground?.landmassCodes[landmass] || undefined) || undefined
}
