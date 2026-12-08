export type Phase = "countdown" | "playing" | "ended"

export type Nation = {index: number, flag: string, capital: number, tiles: number}

export type Seat = {index: number, name: string, nation: number, bot: boolean}

export type Standing = {nation: number, tiles: number}

export type Result = {winner: number, ranking: Standing[], yourTiles: number}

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
    result?: Result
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

export function withResult(match: Match, result: Result): Match {
    return {...match, phase: "ended", result}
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

export function nationOf(match: Match, index: number): Nation | undefined {
    return match.nations.find((nation) => nation.index === index)
}
