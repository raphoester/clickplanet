import {create} from "zustand"
import type {Game, LoopMatch, LoopTick, MatchOver, MinigameEvent, PlaneMatch, PlaneTick, Practice, PracticeRefused} from "../../backends/minigames.ts"

const PLAYING_KEY = "clickplanet-minigame-playing"
const CUT_WAIT_MS = 1_500
const BACKLOG = 600

type Ticks = (tick: PlaneTick | LoopTick) => void

export type MinigamesState = {
    practice: Practice | undefined
    rooms: Partial<Record<Game, Practice>>
    match: PlaneMatch | LoopMatch | undefined
    over: MatchOver | undefined
    cut: boolean
    refused: PracticeRefused["reason"] | undefined
    take: (event: MinigameEvent) => void
    refuse: (reason: PracticeRefused["reason"] | undefined) => void
    close: () => void
    listenForTicks: (onTick: Ticks) => () => void
}

const ticks = new Set<Ticks>()
let backlog: (PlaneTick | LoopTick)[] = []
let cutTimer: ReturnType<typeof setTimeout> | undefined

export const useMinigames = create<MinigamesState>()((set, get) => ({
    practice: undefined,
    rooms: {},
    match: undefined,
    over: undefined,
    cut: false,
    refused: undefined,
    take: (event) => {
        switch (event.kind) {
            case "practice":
                set({rooms: {...get().rooms, [event.practice.game]: event.practice}})
                if (event.practice.game === "plane") set({practice: event.practice})
                if (cutTimer === undefined && (running(get()) || wasPlaying())) cutTimer = setTimeout(() => {
                    cutTimer = undefined
                    backlog = []
                    set({cut: true})
                    forget()
                }, CUT_WAIT_MS)
                return
            case "match":
                clearTimeout(cutTimer)
                cutTimer = undefined
                if (!event.match.watching) remember(event.match.matchId)
                backlog = []
                set({match: event.match, over: undefined, refused: undefined, cut: false})
                return
            case "tick":
                if (!running(get()) || get().cut) return
                if (ticks.size === 0 && backlog.length < BACKLOG) backlog.push(event.tick)
                for (const onTick of ticks) onTick(event.tick)
                return
            case "over":
                forget()
                if (get().match?.matchId === event.over.matchId) set({over: event.over})
                return
            case "calledOff":
                if (get().match?.matchId !== event.matchId) return
                clearTimeout(cutTimer)
                cutTimer = undefined
                forget()
                backlog = []
                set({cut: true})
                return
        }
    },
    refuse: (reason) => set({refused: reason}),
    close: () => {
        clearTimeout(cutTimer)
        cutTimer = undefined
        forget()
        backlog = []
        set({match: undefined, over: undefined, cut: false})
    },
    listenForTicks: (onTick) => {
        ticks.add(onTick)
        const missed = backlog
        backlog = []
        for (const tick of missed) onTick(tick)
        return () => ticks.delete(onTick)
    },
}))

function running(state: MinigamesState): boolean {
    return state.match !== undefined && state.over === undefined
}

function wasPlaying(): boolean {
    try {
        return window.sessionStorage.getItem(PLAYING_KEY) !== null
    } catch {
        return false
    }
}

function remember(matchId: string) {
    try {
        window.sessionStorage.setItem(PLAYING_KEY, matchId)
    } catch (e) {
        console.error("could not keep the match played", e)
    }
}

function forget() {
    try {
        window.sessionStorage.removeItem(PLAYING_KEY)
    } catch (e) {
        console.error("could not forget the match played", e)
    }
}
