import type {Match} from "./match.ts"

export type Difficulty = "easy" | "normal" | "hard"

// A room's map: the same Earth, its tiles further apart (tiny) or closer (huge).
export type MapSize = "tiny" | "small" | "medium" | "big" | "huge"

export const MAP_SIZE_NAMES: Record<MapSize, string> = {tiny: "Tiny", small: "Small", medium: "Medium", big: "Big", huge: "Huge"}

// Where a knocked-out nation's land goes: blank, or to the nation that took its capital.
export type KnockOutLand = "blank" | "taker"

export const KNOCK_OUT_NAMES: Record<KnockOutLand, string> = {blank: "Blank", taker: "To taker"}

// What the room's owner picks for its next match.
export type Settings = {
    lengthMs: number
    seatCount: number
    seatsPerNation: number
    bots: Difficulty
    size: MapSize
    knockOut: KnockOutLand
}

export type SeatPlan = {seatCount: number, seatsPerNation: number}

// Every value the owner may pick: the server's.
export type Offer = {lengthsMs: number[], plans: SeatPlan[], difficulties: Difficulty[], sizes: MapSize[], knockOuts: KnockOutLand[]}

export function seatCountsOf(offer: Offer): number[] {
    return [...new Set(offer.plans.map((plan) => plan.seatCount))].sort((a, b) => a - b)
}

export function perNationOf(offer: Offer, seatCount: number): number[] {
    return offer.plans.filter((plan) => plan.seatCount === seatCount).map((plan) => plan.seatsPerNation).sort((a, b) => a - b)
}

// The settings with a new seat count: the seats a nation stay when the offer has them with it, else the nearest below.
export function withSeatCount(offer: Offer, settings: Settings, seatCount: number): Settings {
    const choices = perNationOf(offer, seatCount)
    const seatsPerNation = choices.includes(settings.seatsPerNation)
        ? settings.seatsPerNation
        : choices.filter((each) => each <= settings.seatsPerNation).at(-1) ?? choices[0] ?? settings.seatsPerNation
    return {...settings, seatCount, seatsPerNation}
}

export function settingsOf(match: Match): Settings {
    return {
        lengthMs: match.lengthMs, seatCount: match.seatCount, seatsPerNation: match.seatsPerNation, bots: match.bots,
        size: match.size, knockOut: match.knockOut,
    }
}

export function freeSeats(match: Match): number {
    return Math.max(0, match.seatCount - match.seats.length)
}

export function minutesOf(ms: number): string {
    return `${Math.round(ms / 60_000)} min`
}
