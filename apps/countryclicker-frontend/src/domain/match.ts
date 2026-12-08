export type Phase = "countdown" | "playing" | "ended"

export type Nation = {index: number, flag: string, capital: number, tiles: number}

export type Seat = {index: number, name: string, nation: number, bot: boolean}

export type Standing = {nation: number, tiles: number, flag: string}

// A seat as the result ranks it: by the tiles it took, in its nation and in the match.
export type SeatResult = {seat: number, name: string, nation: number, bot: boolean, taken: number, nationRank: number, matchRank: number}

// How a match ended, whole: the room's next match may already count down beside it.
export type Result = {
    winner: number
    ranking: Standing[]
    // Most tiles taken first.
    seats: SeatResult[]
    // Your seat in it; unset when you had none.
    you?: number
}

// A match as the stream told it: its state, then each take on it.
export type Match = {
    id: string
    board: string
    phase: Phase
    countdownEndsAt?: Date
    endsAt?: Date
    nations: Nation[]
    seats: Seat[]
    seatCount: number
    seatsPerNation: number
    // Your seat's index; unset when you have no seat.
    you?: number
    // One byte per tile, in tile order: 0 neutral, else the nation's index plus one.
    owners: Uint8Array
    version: number
}

export type Take = {tile: number, owner: number, version: number}

// The match after a take. A take the match already counts, by its version, changes nothing: a reopened stream sends the
// state again.
export function withTake(match: Match, take: Take): Match {
    if (take.version <= match.version) return match
    const index = take.tile - 1
    if (index < 0 || index >= match.owners.length) return {...match, version: take.version}

    const before = match.owners[index]
    const owners = match.owners.slice()
    owners[index] = take.owner
    const nations = match.nations.map((nation) => {
        const owner = nation.index + 1
        if (owner === before && owner !== take.owner) return {...nation, tiles: nation.tiles - 1}
        if (owner === take.owner && owner !== before) return {...nation, tiles: nation.tiles + 1}
        return nation
    })
    return {...match, owners, nations, version: take.version}
}

// Most tiles first; among equals, the nation seated first.
export function ranking(nations: readonly Nation[]): Nation[] {
    return [...nations].sort((a, b) => b.tiles - a.tiles || a.index - b.index)
}

export function yourNation(match: Match): Nation | undefined {
    if (match.you === undefined) return undefined
    const seat = match.seats.find((each) => each.index === match.you)
    return seat === undefined ? undefined : match.nations.find((nation) => nation.index === seat.nation)
}

export function yourResult(result: Result): SeatResult | undefined {
    return result.seats.find((seat) => seat.seat === result.you)
}

export function flagOf(result: Result, nation: number): string | undefined {
    return result.ranking.find((standing) => standing.nation === nation)?.flag
}

// Whether the result should show over the room's state: you played the match that ended, and have no seat in the
// room's next one yet.
export function showsResult(result: Result | undefined, match: Match | undefined): result is Result {
    return result !== undefined && result.you !== undefined && (match === undefined || match.you === undefined || match.phase === "ended")
}

// Whether you are left out of the room's match: it plays or ended, you have no seat in it, and no result of yours shows.
// A guest who came by a link with a full flag and picked no other one is there when the countdown ends.
export function leftOut(match: Match, result: Result | undefined): boolean {
    return match.you === undefined && match.phase !== "countdown" && !showsResult(result, match)
}

// The result's seats with yours first, then the others by tiles taken.
export function yoursFirst(result: Result): SeatResult[] {
    const yours = result.seats.filter((seat) => seat.seat === result.you)
    return [...yours, ...result.seats.filter((seat) => seat.seat !== result.you)]
}

export function nationOf(match: Match, index: number): Nation | undefined {
    return match.nations.find((nation) => nation.index === index)
}

// 1st, 2nd, 3rd, 4th... 11th, 12th, 13th, 21st.
export function ordinal(n: number): string {
    const teen = n % 100 >= 11 && n % 100 <= 13
    const suffix = teen ? "th" : ({1: "st", 2: "nd", 3: "rd"} as Record<number, string>)[n % 10] ?? "th"
    return `${n}${suffix}`
}
