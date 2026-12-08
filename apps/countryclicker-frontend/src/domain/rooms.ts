import type {Match, Phase} from "./match.ts"

// A room as the public list shows it.
export type RoomListing = {
    id: string
    phase: Phase
    countdownEndsAt?: Date
    seatCount: number
    seatsPerNation: number
    lengthMs: number
    // The owner holds the countdown: countdownEndsAt means nothing.
    stopped: boolean
    // The nations guests play for, with how many guests each.
    nations: {flag: string, humans: number}[]
    humans: number
}

// The link to a room: the page with ?r=<match id>.
export const ROOM_PARAM = "r"

export function roomOf(url: URL): string | undefined {
    const id = url.searchParams.get(ROOM_PARAM)?.trim()
    return id ? id : undefined
}

export function roomLink(url: URL, id: string): string {
    const link = new URL(url.origin + url.pathname)
    link.searchParams.set(ROOM_PARAM, id)
    return link.toString()
}

export function withoutRoom(url: URL): string {
    const rest = new URL(url.toString())
    rest.searchParams.delete(ROOM_PARAM)
    return rest.pathname + rest.search + rest.hash
}

// Whether the room has a seat for flag, your own seat left out: its nation has a free seat, or the room has room for
// one more nation. The server refuses too a new nation whose capital touches another's: the page learns it on the try.
export function hasSeat(match: Match, flag: string): boolean {
    const seats = match.seats.filter((seat) => seat.index !== match.you)
    const seated = (nation: number) => seats.filter((seat) => seat.nation === nation).length
    const nation = match.nations.find((each) => each.flag === flag && seated(each.index) > 0)
    if (nation !== undefined) return seated(nation.index) < match.seatsPerNation
    const nations = match.nations.filter((each) => seated(each.index) > 0).length
    return match.seatsPerNation > 0 && nations < match.seatCount / match.seatsPerNation
}

// Your flag in the match: your nation's.
export function yourFlag(match: Match): string | undefined {
    const seat = match.seats.find((each) => each.index === match.you)
    return seat === undefined ? undefined : match.nations.find((nation) => nation.index === seat.nation)?.flag
}
