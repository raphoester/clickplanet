import type {Key} from "../i18n/translator.ts"

export const TAP_HINT_MS = 7000
export const GUIDE_MS = 10_000

export type Figure = "tiles" | "share" | "gained" | "taken" | "points" | "today" | "battle" | "battleKnockOut"

export const FIGURES: Record<Figure, Key> = {
    tiles: "board.figure.tiles",
    share: "board.figure.share",
    gained: "board.figure.gained",
    taken: "board.figure.taken",
    points: "board.figure.points",
    today: "board.figure.today",
    battle: "board.figure.battle",
    battleKnockOut: "board.figure.battleKnockOut",
}
