import type {ClickStock} from "@clickplanet/ui/clickBudget.ts"
import type {Difficulty, KnockOutLand, MapSize, Offer} from "./roomSettings.ts"

export type Phase = "countdown" | "playing" | "ended"

// A nation out holds no tile, wiped out or knocked out: its seats play no more.
export type Nation = {index: number, flag: string, capital: number, tiles: number, out: boolean}

// The six charges a box holds: ClickPlanet's refill, spread, enclose, shield, virus and bomb, in its inventory's order.
export type ChargeKind = "refill" | "spread" | "enclose" | "shield" | "virus" | "bomb"

export const CHARGE_KINDS: readonly ChargeKind[] = ["refill", "spread", "enclose", "shield", "virus", "bomb"]

// What a seat holds of each charge.
export type Charges = Record<ChargeKind, number>

export const NO_CHARGES: Charges = {refill: 0, spread: 0, enclose: 0, shield: 0, virus: 0, bomb: 0}

// The match's loot rules the page needs: a bomb's range and rings, the most of each charge a seat holds, and the most
// shields a placement leaves on a tile.
export type LootRules = {bombRange: number, bombRings: number, held: Charges, shieldPerTile: number}

// `guest` is the guest's id, what a kick names; empty for a bot. `owner`: the room's owner sits here.
export type Seat = {index: number, name: string, nation: number, bot: boolean, charges: Charges, guest: string, owner: boolean}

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
    // Where a knocked-out nation's land goes.
    knockOut: KnockOutLand
    // The owner holds the countdown: countdownEndsAt means nothing.
    stopped: boolean
    // What you may pick for the room's next match: only when you own the room, while it counts down.
    offer?: Offer
    // Your seat's index; unset when you have no seat.
    you?: number
    // One byte per tile, in tile order: 0 neutral, else the nation's index plus one.
    owners: Uint8Array
    // Each tile with shields on it, by wire id: a capital's, and the ones its nation placed.
    shields: ReadonlyMap<number, number>
    // The arc a bomb clears around the tile it hits, in radians.
    bombRadius: number
    loot: LootRules
    // The tiles a box lies on, by wire id.
    boxes: ReadonlySet<number>
    // The tiles a live virus infects, by wire id.
    infected: ReadonlySet<number>
    version: number
    // You own the room: its first arrival still in it. The owner kicks.
    owner: boolean
    // The clicks your seat holds, as the server told them with this state: only while the match plays.
    budget?: ClickStock
    // What a click on a tile of another nation spends: one on any other.
    enemyCost: number
    // You were kicked from the room: you never come back to it.
    kicked: boolean
}

// A click that hit a tile: it changed hands, or a shield took it and the tile kept its owner. `shields` is the tile's
// count after it; `seat` clicked it. `cut`: the land it cut off from its nation's capital, blank now; empty in a claim.
export type Take = {tile: number, owner: number, seat: number, version: number, shields: number, cut: number[]}

// A bomb that went off, whole: the tiles it blanked, and the shielded ones it struck with the shields each kept.
export type Blast = {
    tile: number
    seat: number
    version: number
    cleared: number[]
    struck: {tile: number, shields: number}[]
    // The bombs the seat holds after it.
    bombs: number
    // The land it cut off from its nations' capitals, the bomber's own included: blank now.
    cut: number[]
}

// A nation whose capital another took, whole: every other tile of its land went blank (`cleared`) or to the taker
// (`taken`), with no shield. `cut`: the taker's land the hand-over cut off from its capital, blank now.
export type KnockOut = {
    nation: number
    by: number
    seat: number
    tile: number
    version: number
    taken: number[]
    cleared: number[]
    cut: number[]
}

// What a charge took at one version: a spread's ring, an enclosure's pockets, or a virus's use or tick. A virus's
// `infected` is every tile it infects now; `ended`, it left the map and its tiles are cured.
export type Claim = {
    kind: ChargeKind
    seat: number
    tile: number
    version: number
    takes: Take[]
    infected: number[]
    ended: boolean
    charges: Charges
    // The land it cut off from its nations' capitals: blank now.
    cut: number[]
}

// A box a take opened: what the seat kept of it, and what it holds now. A full stack keeps 0.
export type Loot = {tile: number, seat: number, kind: ChargeKind, gained: number, charges: Charges}

// A shield a seat put on a tile of its nation: the tile's shields after it, and what the seat holds now.
export type Placement = {tile: number, seat: number, version: number, shields: number, charges: Charges}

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
    blank(owners, tiles, shields, take.cut)
    const changed = match.owners[index] === take.owner ? take.cut : [take.tile, ...take.cut]
    return {...match, owners, nations: counted(match, tiles), shields, infected: cured(match.infected, changed), version: take.version}
}

// The match after a bomb: its blank and its strikes, at one version.
export function withBlast(match: Match, blast: Blast): Match {
    if (blast.version <= match.version) return match
    const owners = match.owners.slice()
    const tiles = new Map<number, number>()
    const shields = new Map(match.shields)
    blank(owners, tiles, shields, blast.cleared)
    for (const {tile, shields: left} of blast.struck) setShields(shields, tile, left)
    blank(owners, tiles, shields, blast.cut)
    return {
        ...match, owners, nations: counted(match, tiles), shields, seats: bombed(match, blast.seat, blast.bombs),
        infected: cured(match.infected, [...blast.cleared, ...blast.cut]), version: blast.version,
    }
}

// The match after a knock-out: the nation out, its land blank or the taker's, at one version.
export function withKnockOut(match: Match, knockOut: KnockOut): Match {
    if (knockOut.version <= match.version) return match
    const owners = match.owners.slice()
    const tiles = new Map<number, number>()
    const shields = new Map(match.shields)
    for (const tile of knockOut.taken) {
        if (tile >= 1 && tile <= owners.length) move(owners, tiles, tile, knockOut.by + 1)
        shields.delete(tile)
    }
    blank(owners, tiles, shields, knockOut.cleared)
    blank(owners, tiles, shields, knockOut.cut)
    const nations = counted(match, tiles).map((nation) => nation.index === knockOut.nation ? {...nation, out: true} : nation)
    const changed = [...knockOut.taken, ...knockOut.cleared, ...knockOut.cut]
    return {...match, owners, nations, shields, infected: cured(match.infected, changed), version: knockOut.version}
}

// The match after a charge's claim: every take in it at one version, and the virus's tiles.
export function withClaim(match: Match, claim: Claim): Match {
    if (claim.version <= match.version) return match
    const owners = match.owners.slice()
    const tiles = new Map<number, number>()
    const shields = new Map(match.shields)
    const changed: number[] = []
    for (const take of claim.takes) {
        if (take.tile < 1 || take.tile > owners.length) continue
        if (owners[take.tile - 1] !== take.owner) changed.push(take.tile)
        move(owners, tiles, take.tile, take.owner)
        setShields(shields, take.tile, take.shields)
    }
    let infected = cured(match.infected, changed)
    if (claim.kind === "virus") {
        const next = new Set(infected)
        for (const tile of claim.infected) next.add(tile)
        if (claim.ended) for (const tile of claim.infected) next.delete(tile)
        infected = next
    }
    blank(owners, tiles, shields, claim.cut)
    infected = cured(infected, claim.cut)
    return {
        ...match, owners, nations: counted(match, tiles), shields, seats: charged(match, claim.seat, claim.charges),
        infected, version: claim.version,
    }
}

// A refill a seat used, ClickPlanet's: its clicks are full, and what it holds now. It changes no tile.
export type Refill = {seat: number, charges: Charges}

export function withRefill(match: Match, refill: Refill): Match {
    return {...match, seats: charged(match, refill.seat, refill.charges)}
}

// The match after a box opened: it leaves the map, and the seat holds what it kept.
export function withLoot(match: Match, loot: Loot): Match {
    const boxes = new Set(match.boxes)
    boxes.delete(loot.tile)
    return {...match, boxes, seats: charged(match, loot.seat, loot.charges)}
}

export function withDropped(match: Match, tiles: readonly number[]): Match {
    return {...match, boxes: new Set([...match.boxes, ...tiles])}
}

// The match after a shield placed: the tile's count, and the seat's charges, at one version.
export function withPlacement(match: Match, placement: Placement): Match {
    if (placement.version <= match.version) return match
    const shields = new Map(match.shields)
    setShields(shields, placement.tile, placement.shields)
    return {...match, shields, seats: charged(match, placement.seat, placement.charges), version: placement.version}
}

function bombed(match: Match, seat: number, bombs: number): Seat[] {
    return match.seats.map((each) => each.index === seat ? {...each, charges: {...each.charges, bomb: bombs}} : each)
}

function charged(match: Match, seat: number, charges: Charges): Seat[] {
    return match.seats.map((each) => each.index === seat ? {...each, charges} : each)
}

// A tile that changed owner is cured.
function cured(infected: ReadonlySet<number>, tiles: readonly number[]): ReadonlySet<number> {
    if (!tiles.some((tile) => infected.has(tile))) return infected
    const next = new Set(infected)
    for (const tile of tiles) next.delete(tile)
    return next
}

// blank makes each tile neutral, with no shield.
function blank(owners: Uint8Array, tiles: Map<number, number>, shields: Map<number, number>, blanked: readonly number[]) {
    for (const tile of blanked) {
        if (tile >= 1 && tile <= owners.length) move(owners, tiles, tile, 0)
        shields.delete(tile)
    }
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

// Whether your nation is out: you watch the end, and cannot click.
export function youAreOut(match: Match): boolean {
    return yourNation(match)?.out === true
}

// What your click on the tile spends: more on a tile another nation holds, and nothing to open a box on your own land.
export function clickCost(match: Match, tile: number): number {
    const owner = match.owners[tile - 1] ?? 0
    const yours = yourNation(match)
    if (yours !== undefined && owner === yours.index + 1 && match.boxes.has(tile)) return 0
    if (owner === 0 || yours === undefined || owner === yours.index + 1) return 1
    return match.enemyCost
}

// Whether your click on the tile strikes a shield: another nation's tile with shields on it.
export function strikes(match: Match, tile: number): boolean {
    const owner = match.owners[tile - 1] ?? 0
    const yours = yourNation(match)
    return owner !== 0 && owner !== (yours === undefined ? 0 : yours.index + 1) && (match.shields.get(tile) ?? 0) > 0
}

// What a tap with shield on does, ClickPlanet's placementOf: a shield on your own tile below the cap, nothing on one at
// it, a plain click on any other. A box on your land is opened, as with shield off.
export type ShieldTap = "place" | "full" | "open" | "click"

export function shieldTapOf(match: Match, tile: number): ShieldTap {
    const yours = yourNation(match)
    if (yours === undefined || match.owners[tile - 1] !== yours.index + 1) return "click"
    if (match.boxes.has(tile)) return "open"
    return (match.shields.get(tile) ?? 0) >= match.loot.shieldPerTile ? "full" : "place"
}

export function yourCharges(match: Match): Charges {
    return match.seats.find((seat) => seat.index === match.you)?.charges ?? NO_CHARGES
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

// A nation of the result, at its place: the tiles it held at the end, and the takes of its players, most first.
export type NationResult = {place: number, nation: number, flag: string, tiles: number, taken: number, seats: SeatResult[]}

export function nationsOf(result: Result): NationResult[] {
    return result.ranking.map((standing, i) => {
        const seats = result.seats
            .filter((seat) => seat.nation === standing.nation)
            .sort((a, b) => a.nationRank - b.nationRank)
        const taken = seats.reduce((sum, seat) => sum + seat.taken, 0)
        return {place: i + 1, nation: standing.nation, flag: standing.flag, tiles: standing.tiles, taken, seats}
    })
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
