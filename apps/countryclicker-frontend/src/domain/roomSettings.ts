import type {Match} from "./match.ts"

export type Difficulty = "easy" | "normal" | "hard"

// What the room's owner picks for its next match.
export type Settings = {lengthMs: number, seatCount: number, seatsPerNation: number, bots: Difficulty}

export type SeatPlan = {seatCount: number, seatsPerNation: number}

// Every value the owner may pick: the server's.
export type Offer = {lengthsMs: number[], plans: SeatPlan[], difficulties: Difficulty[]}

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
    return {lengthMs: match.lengthMs, seatCount: match.seatCount, seatsPerNation: match.seatsPerNation, bots: match.bots}
}

export function freeSeats(match: Match): number {
    return Math.max(0, match.seatCount - match.seats.length)
}

export function minutesOf(ms: number): string {
    return `${Math.round(ms / 60_000)} min`
}
