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

// The settings with a new seat count. The seats a nation are the ones the owner asked for when the offer pairs them with
// that count, else the nearest it does pair, the smaller of two as near: a count that cannot hold the owner's choice
// does not lose it for the next count.
export function withSeatCount(offer: Offer, settings: Settings, seatCount: number, asked: number = settings.seatsPerNation): Settings {
    const nearest = perNationOf(offer, seatCount).reduce<number | undefined>(
        (best, each) => best === undefined || Math.abs(each - asked) < Math.abs(best - asked) ? each : best,
        undefined,
    )
    return {...settings, seatCount, seatsPerNation: nearest ?? settings.seatsPerNation}
}

export function sameSettings(one: Settings, other: Settings): boolean {
    return one.lengthMs === other.lengthMs && one.seatCount === other.seatCount && one.seatsPerNation === other.seatsPerNation
        && one.bots === other.bots && one.size === other.size && one.knockOut === other.knockOut
}

// The setting the owner's pick changed: the row its refusal is said on.
export type SettingName = "size" | "seatCount" | "seatsPerNation" | "lengthMs" | "bots" | "knockOut"

const SETTING_NAMES: readonly SettingName[] = ["size", "seatCount", "seatsPerNation", "lengthMs", "bots", "knockOut"]

export function changedSetting(from: Settings, to: Settings): SettingName | undefined {
    return SETTING_NAMES.find((name) => from[name] !== to[name])
}

// Why a save did not stay. The server refuses a change in the lobby for the seats taken or for the map
// (FailedPrecondition, one code for both); the page tells them apart from the seats it shows.
export type SaveFailure = "refused" | "limited" | "lost"

export function refusalWords(match: Match, refused: Settings, failure: SaveFailure): string {
    switch (failure) {
        case "limited":
            return "Too many changes. Wait a moment"
        case "lost":
            return "No answer. Check your network"
        case "refused":
            break
    }
    const nations = Math.floor(refused.seatCount / refused.seatsPerNation)
    if (match.nations.length > nations) return `${match.nations.length} nations are seated, not ${nations}`
    const seated = Math.max(0, ...match.nations.map((nation) => match.seats.filter((seat) => seat.nation === nation.index).length))
    if (seated > refused.seatsPerNation) return `A nation has ${seated} players seated`
    if (refused.size !== match.size) return "A nation has no place on that map"
    return "The room did not take it"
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
