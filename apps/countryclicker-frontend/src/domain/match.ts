import type {Difficulty, MapSize, Offer} from "./roomSettings.ts"

export type Phase = "countdown" | "playing" | "ended"

// A nation wiped out held no tile: its seats play no more.
export type Nation = {index: number, flag: string, capital: number, tiles: number, out: boolean}

// `guest` is the guest's id, what a kick names; empty for a bot.
export type Seat = {index: number, name: string, nation: number, bot: boolean, bombs: number, guest: string}

export type Standing = {nation: number, tiles: number, flag: string}

// A seat as the result ranks it: by the tiles it took, in its nation and in the match.
export type SeatResult = {seat: number, name: string, nation: number, bot: boolean, taken: number, nationRank: number, matchRank: number}

// Why a match ended: its time ran out, or one nation stood alone.
export type EndReason = "time" | "lastStanding"

// How a match ended, whole: the room's next match may already count down beside it.
export type Result = {
    reason: EndReason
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
    lengthMs: number
    bots: Difficulty
    // The size of the room's map: board names the board it is.
    size: MapSize
    // The owner holds the countdown: countdownEndsAt means nothing.
    stopped: boolean
    // What you may pick for the room's next match: only when you own the room, while it counts down.
    offer?: Offer
    // Your seat's index; unset when you have no seat.
    you?: number
    // One byte per tile, in tile order: 0 neutral, else the nation's index plus one.
    owners: Uint8Array
    // Each tile with shields on it, by wire id: only a capital its nation still holds has some.
    shields: ReadonlyMap<number, number>
    // When every seat of a nation still standing gets its next bomb; unset when the match ends first.
    nextBombAt?: Date
    // The arc a bomb clears around the tile it hits, in radians.
    bombRadius: number
    version: number
    // You own the room: its first arrival still in it. The owner kicks.
    owner: boolean
    // You were kicked from the room: you never come back to it.
    kicked: boolean
}

// A click that hit a tile: it changed hands, or a shield took it and the tile kept its owner. `shields` is the tile's
// count after it.
export type Take = {tile: number, owner: number, version: number, shields: number}

// A bomb that went off, whole: the tiles it blanked, and the shielded ones it struck with the shields each kept.
export type Blast = {
    tile: number
    seat: number
    version: number
    cleared: number[]
    struck: {tile: number, shields: number}[]
    // The bombs the seat holds after it.
    bombs: number
}

// Each seat's bombs after a grant, by seat index, and when the next one comes.
export type Grant = {bombs: number[], nextBombAt?: Date}

// The match after a take. A change the match already counts, by its version, changes nothing: a reopened stream sends
// the state again.
export function withTake(match: Match, take: Take): Match {
    if (take.version <= match.version) return match
    const index = take.tile - 1
    if (index < 0 || index >= match.owners.length) return {...match, version: take.version}

    const owners = match.owners.slice()
    const tiles = new Map<number, number>()
    move(owners, tiles, take.tile, take.owner)
    const shields = new Map(match.shields)
    setShields(shields, take.tile, take.shields)
    return {...match, owners, nations: counted(match, tiles), shields, version: take.version}
}

// The match after a bomb: its blank and its strikes, at one version.
export function withBlast(match: Match, blast: Blast): Match {
    if (blast.version <= match.version) return match
    const owners = match.owners.slice()
    const tiles = new Map<number, number>()
    const shields = new Map(match.shields)
    for (const tile of blast.cleared) {
        if (tile >= 1 && tile <= owners.length) move(owners, tiles, tile, 0)
        shields.delete(tile)
    }
    for (const {tile, shields: left} of blast.struck) setShields(shields, tile, left)
    const seats = match.seats.map((seat) => seat.index === blast.seat ? {...seat, bombs: blast.bombs} : seat)
    return {...match, owners, nations: counted(match, tiles), shields, seats, version: blast.version}
}

export function withGrant(match: Match, grant: Grant): Match {
    const seats = match.seats.map((seat) => ({...seat, bombs: grant.bombs[seat.index] ?? seat.bombs}))
    return {...match, seats, nextBombAt: grant.nextBombAt}
}

// move gives tile to owner, and counts the change in each nation's tiles.
function move(owners: Uint8Array, tiles: Map<number, number>, tile: number, owner: number) {
    const before = owners[tile - 1]
    if (before === owner) return
    owners[tile - 1] = owner
    tiles.set(before, (tiles.get(before) ?? 0) - 1)
    tiles.set(owner, (tiles.get(owner) ?? 0) + 1)
}

function setShields(shields: Map<number, number>, tile: number, count: number) {
    if (count > 0) shields.set(tile, count)
    else shields.delete(tile)
}

// The nations after their tiles moved: one left with none is out for good.
function counted(match: Match, moved: ReadonlyMap<number, number>): Nation[] {
    return match.nations.map((nation) => {
        const change = moved.get(nation.index + 1) ?? 0
        if (change === 0) return nation
        const tiles = nation.tiles + change
        return {...nation, tiles, out: nation.out || (match.phase === "playing" && tiles === 0)}
    })
}

// Whether your nation was wiped out: you watch the end, and cannot click.
export function youAreOut(match: Match): boolean {
    return yourNation(match)?.out === true
}

export function yourBombs(match: Match): number {
    return match.seats.find((seat) => seat.index === match.you)?.bombs ?? 0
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
