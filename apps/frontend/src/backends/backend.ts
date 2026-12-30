import {BonusReward, BonusRules, Charges, Switches} from "../domain/bonus.ts"
import {Wave} from "@clickplanet/globe/domain/blast.ts"
import {QuizOffer, QuizOutcome, QuizQuestion} from "../domain/quiz.ts"
import {Allegiance} from "../domain/allegiance.ts"
import {Rally} from "../domain/rallies.ts"

export interface TileClicker {
    // cost is what the page counts the click takes from the bank until the server answers: less inside a rally's ring.
    clickTile(tileId: number, countryId: string, switches?: Switches, cost?: number): Promise<void>
    // A vanished PvE target must never turn into a conquest.
    strikeWorldVoid?(tileId: number, countryId: string, target: VoidTarget, switches?: Switches, cost?: number): Promise<void>
    supportingVoid?(): MapVersion | undefined
    advanceWorldVoid?(tileId: number, countryId: string, opening: MapVersion): Promise<VoidAdvance | undefined>
}

// Every write of the map counts one in seq; epoch is the second the server started, when seq started from 0.
export type MapVersion = {
    epoch: number
    seq: number
}

// Both ends inclusive.
export type TileRange = {
    start: number
    end: number
}

export type VoidTarget = {opening: MapVersion, born: number}
export type VoidAdvance = {
    result: "placed" | "shield" | "defence" | "wait" | "limit" | "cleared" | "blocked" | "covered" | "detached"
    patch?: VoidPatch
}
export type VoidSeedBlock = "maturity" | "companion" | "birth" | "recovery" | "cover" | "helpers"
export type VoidCell = {
    // A heart's hp is its current energy. Ordinary tiles have no energy capacity.
    tileId: number, born: number, hp: number, energyCapacity: number, core: number,
    source: number, gestation: number, dying: number, open: boolean, contracting: boolean,
    nursery?: boolean, budding?: boolean, seeding?: boolean, seedBlock?: VoidSeedBlock,
    level?: number, levelProgress?: number, nextLevelTiles?: number, nextLevelBeats?: number, levelHeld?: boolean,
    aidFrom?: number, remoteAid?: boolean, movedFrom?: number,
}
export type VoidLink = {fromTile: number, toTile: number, remaining: number}
export type VoidMigration = {
    fromTile: number, toTile: number, remainingBeats: number, flightBeats: number, held: boolean,
}
export type VoidPatch = {
    version: MapVersion, opening: MapVersion, area: number, hearts: number, origin: number,
    support?: {opening: MapVersion, cost: number, left: number}
    spore?: number, extraSpores?: readonly number[], sporeInBeats?: number, counterattackBeats?: number,
    migration?: VoidMigration, colonies?: readonly number[],
    seedWindow?: {minimumTiles: number, waitBeats: number, suspended: boolean, chargingTile: number,
        colonyTiles?: number, journeyBeats?: number, landedFrom?: number, movingHearts?: number},
    remainingBeats: number, paused: boolean, cells: readonly VoidCell[], freed: readonly number[],
    routes?: readonly VoidLink[], disarmed?: readonly number[],
}

export type Ownerships = {
    worldVoid?: VoidPatch
    range: TileRange
    version: MapVersion
    bindings: Pick<ReadonlyMap<number, string>, "get">
    shields: Pick<ReadonlyMap<number, number>, "get">
    // The flags knocked out on the map read.
    knockedOut: readonly string[]
    // The capitals the arena gave the flags with no ground: each seat's tile, and its flag.
    seats: ReadonlyMap<number, string>
    // The virus that infects each tile of the range a live one infects.
    infected: Map<number, string>
}

// A read lists every row; a change lists the rows that changed, a flag that left the map at 0.
export type Counts = {
    version: MapVersion
    countries: ReadonlyMap<string, number>
    // Each row whole: a flag it does not list holds none of the landmass.
    landmasses: ReadonlyMap<number, ReadonlyMap<string, number>>
    // Each row whole, as the landmasses'.
    provinces: ReadonlyMap<number, ReadonlyMap<string, number>>
}

export interface OwnershipsGetter {
    getOwnerships(
        ranges: readonly TileRange[],
        callback: (ownerships: Ownerships) => void,
        signal?: AbortSignal,
    ): Promise<void>

    getHoldings(signal?: AbortSignal): Promise<Counts>

    // The flag each locked province is locked to.
    getFortresses(signal?: AbortSignal): Promise<Map<number, string>>
}

export type TileHolder = {
    accountId: string
    countryCode: string
    takenAt: number
}

export interface TileHolders {
    tileHolder(tile: number, signal?: AbortSignal): Promise<TileHolder | undefined>
}

// The tiles of a landmass one account's takes hold for one flag.
export type LandmassHolder = {
    accountId: string
    countryCode: string
    tiles: number
}

export type LandmassState = {
    holders: LandmassHolder[]
}

export interface LandmassReader {
    landmass(landmass: number, signal?: AbortSignal): Promise<LandmassState>
}

export type ProvinceFortification = {
    accountId: string
    countryCode: string
    at: number
}

export type ProvinceState = {
    lastFortification: ProvinceFortification | undefined
}

export interface ProvinceReader {
    province(province: number, signal?: AbortSignal): Promise<ProvinceState>
}

export type Update = {
    tile: number,
    previousCountry: string | undefined,
    newCountry: string | undefined,
    clicked: boolean,
    shields: number,
    version: MapVersion,
    // The account whose click took the tile: only with clicked, and none for a take that names no account.
    by?: string,
}

export interface UpdatesListener {
    listenForVoid?(callback: (change: VoidPatch) => void): () => void

    listenForUpdates(callback: (update: Update) => void): () => void

    listenForUpdatesBatch(
        callback: (updates: Update[]) => void,
    ): () => void

    // Each time the stream opens: every change after this version will follow. A listener that comes late hears at once the version the stream already passed.
    listenForOpenings(callback: (version: MapVersion) => void): () => void

    listenForHoldings(callback: (change: Counts) => void): () => void

    listenForFortifications(callback: (fortification: Fortification) => void): () => void

    listenForKnockOuts(callback: (knockOut: KnockOut) => void): () => void

    listenForCutOffs(callback: (cutOff: CutOff) => void): () => void
}

export type Fortification = {
    province: number
    countryId: string
    tile: number
    version: MapVersion
}

// A flag knocked out: another flag took its capital, and every other tile it held went blank.
export type KnockOut = {
    countryId: string
    byCountryId: string
    tile: number
    cleared: number[]
    version: MapVersion
}

// A flag's land cut from its capital by a take: every tile of it went blank.
export type CutOff = {
    countryId: string
    byCountryId: string
    tile: number
    cleared: number[]
    version: MapVersion
}

// A box in flight: a question mark, since what it holds is drawn when it is caught.
export type BoxOffer = {
    token: string

    seed: number

    expiresAt: number
}

export type Enclosure = {
    countryId: string
    closingTile: number
    wall: number[]
    filled: number[]
    // Each lost a shield and kept its flag.
    struck: {tile: number, shields: number}[]
    version: MapVersion
    yours?: boolean
}

export type SpreadClick = {
    countryId: string
    tile: number
    spread: number[]
}

export type BonusHandlers = {
    onEnclosed: (enclosure: Enclosure) => void
    onVirusSpread: (spread: VirusSpread) => void
    // The mines of the flag the server says the page plays for: read again as each stream opens and the flag changes.
    onMines: (mines: Minefield) => void
    // A mine a player of the page's flag laid: no other flag hears of it.
    onMineLaid: (laid: MineLaid) => void
    onMinesExploded: (explosion: MinesExploded) => void
    // The traps of the flag the server says the page plays for: read again as each stream opens and the flag changes.
    onTraps: (traps: Trapline) => void
    // A trap a player of the page's flag laid: no other flag hears of it.
    onTrapLaid: (laid: TrapLaid) => void
    // A trap a take sprang, whatever its flag: told after the take's own event.
    onTrapSprung: (sprung: TrapSprung) => void
    // Every rally still on, of every flag: read again as each stream opens.
    onRallies: (rallies: Rally[]) => void
    // A rally a player called, whatever its flag.
    onRallyCalled: (rally: Rally) => void
    onSpread: (spread: SpreadClick) => void
    onCharges: (charges: Charges) => void
    onRules: (rules: BonusRules) => void
}

export type ClaimedBonus = {
    reward: BonusReward
    charges: Charges
}

export interface BonusListener {
    listenForBonuses(handlers: BonusHandlers): () => void
}

// The boxes offered to the page, on a stream of their own. A box caught pays nothing itself: what it held is a grant
// on planet's stream a moment after.
export interface BoxCatcher {
    listenForBoxes(onOffered: (offer: BoxOffer) => void): () => void

    // What the box held, as planet's stream tells it; undefined when the hand had room for none.
    claimBox(token: string): Promise<BonusReward | undefined>
}

// For a charge granted elsewhere, as a sign-in's refill: the holder tells its listeners again.
export interface ChargesRefresher {
    refreshCharges(): Promise<void>
}

// Bonuses has no stream: its rules are read again when the set in force changes.
export interface GrantRulesRefresher {
    refreshGrantRules(): Promise<void>
}

export interface QuizMaster {
    listenForQuizzes(onOffered: (offer: QuizOffer) => void): () => void

    openQuiz(token: string): Promise<QuizQuestion>

    // Right or wrong: what a right answer won comes a moment after, as a reward.
    answerQuiz(token: string, choice: number, countryId: string): Promise<QuizOutcome>

    listenForRewards(onRewarded: (reward: BonusReward) => void): () => void
}

// Each charge a grant gave the page's account, as planet's stream tells it: a right answer's, a level's.
export interface GrantSource {
    listenForGrants(onGranted: (rewards: BonusReward[]) => void): () => void
}

// Each session token a call of the page carried: a stream that reads its token only as it opens follows it.
export interface SessionSource {
    listenForSessions(onSession: (token: string) => void): () => void
}

export type GlobePoint = {x: number, y: number, z: number}

export type BombDrop = {
    tile: number | undefined

    point: GlobePoint

    countryId: string

    radius: number

    cleared: number[]

    // Each lost a shield, or to a wave as many as its water struck, and kept its flag.
    struck: {tile: number, shields: number}[]

    version: MapVersion

    // A bomb at sea that reached a coast.
    wave?: Wave

    // The account that dropped it, when the drop names one.
    by?: string
}

export interface Bomber {
    listenForBombs(onDropped: (drop: BombDrop) => void): () => void

    dropBomb(target: GlobePoint, countryId: string): Promise<void>
}

// One use or tick of a virus: no tile update comes for its tiles.
export type VirusSpread = {
    virus: string

    // The flag it takes tiles for, and the flag of the tile it was used on: it spreads into every enemy flag's land.
    countryId: string
    victimCountryId: string

    // Each is countryId's now, and infected.
    taken: number[]

    // Each lost a shield and kept its flag.
    struck: {tile: number, shields: number}[]

    // It spreads no more: every tile it infects is cured.
    ended: boolean

    version: MapVersion

    // The account that used it: only on the event of its use, whose one taken tile is the tile it was used on.
    by?: string
}

export interface Infector {
    useVirus(tileId: number, countryId: string, target?: VoidTarget): Promise<void>
}

export type Minefield = {
    // The flag the server says the page plays for; empty for none.
    countryId: string
    tiles: number[]
    version: MapVersion
}

// A mine laid changes no tile: its tile holds it while the tile has not changed since version.
export type MineLaid = {
    countryId: string
    tile: number
    version: MapVersion
}

// The mines a take set off, every mine a blast reached going off too, in order: no tile update comes for their tiles.
export type MinesExploded = {
    blasts: MineBlast[]
    version: MapVersion
}

export type MineBlast = {
    // The tile the mine was on.
    tile: number
    // The mine's flag, whose each tile taken is now.
    countryId: string
    taken: number[]

    // Each lost a shield and kept its flag.
    struck: {tile: number, shields: number}[]
}

export interface Miner {
    layMine(tileId: number, countryId: string): Promise<void>
}

export type Trapline = {
    // The flag the server says the page plays for; empty for none.
    countryId: string
    tiles: number[]
    version: MapVersion
}

// A trap laid changes no tile: its tile holds it while the tile has not changed since version.
export type TrapLaid = {
    countryId: string
    tile: number
    version: MapVersion
}

// A trap a take by another flag sprang: the taker kept the tile and lost clicks from its bank, to nobody.
export type TrapSprung = {
    tile: number
    // The trap's flag.
    countryId: string
    // What left the taker's bank.
    clicks: number
    // The take was the page's account's: its bank is lower now.
    yours: boolean
}

export interface Trapper {
    layTrap(tileId: number, countryId: string): Promise<void>
}

export interface Rallier {
    callRally(point: GlobePoint, countryId: string): Promise<Rally>
}

export interface Refiller {
    useRefill(countryId: string): Promise<void>
}

export interface Shielder {
    placeShield(tileId: number, countryId: string): Promise<void>
}

export interface AllegianceSource {
    listenForAllegiance(callback: (allegiance: Allegiance | undefined) => void): () => void

    pledgeAllegiance(countryId: string): Promise<void>
    pledgeVoid?(countryId: string, opening: MapVersion, supporting: boolean): Promise<void>

    refreshAllegiance(): Promise<void>
}

// The arena that plays finished under its rules: its map takes no play until it closes. Told once, as it finishes: a
// stream opened later hears nothing.
export interface ArenaFinishSource {
    listenForArenaFinishes(callback: (arenaId: string) => void): () => void
}

export type MoveOffer = {
    countryId: string
    tiles: number
}

export type MoveStatus = {
    state: "available" | "used" | "paused" | "empty"
    seasonId: string
    tiles: number
    allHeldFor?: string
    closesAt?: number
    roundEndsAt?: number
    changeableAt?: number
    offer?: MoveOffer
}

export interface MoveOfferSource {
    getMoveStatus(): Promise<MoveStatus | undefined>
    listenForMoveStatus(callback: (status: MoveStatus | undefined) => void): () => void
    moveTiles(countryId: string, seasonId: string): Promise<void>
    keepTiles(countryId: string): Promise<void>
}

export class AllegianceLockedError extends Error {
    constructor(readonly allegiance: Allegiance, options?: ErrorOptions) {
        super(`this player plays for ${allegiance.countryId} for now`, options)
        this.name = "AllegianceLockedError"
    }
}

export class ShieldRefusedError extends Error {
    constructor(options?: ErrorOptions) {
        super("the tile is not this player's, or holds all the shields it can", options)
        this.name = "ShieldRefusedError"
    }
}

// The tile was no enemy tile, or held a shield: the virus stays in the hand.
export class VirusRefusedError extends Error {
    constructor(options?: ErrorOptions) {
        super("a virus takes only an enemy tile with no shield", options)
        this.name = "VirusRefusedError"
    }
}

// The tile was not the flag's, held a mine already, or was a capital the knock-out plays on: the mine stays in the hand.
export class MineRefusedError extends Error {
    constructor(options?: ErrorOptions) {
        super("a mine goes only on a tile of your flag with no mine", options)
        this.name = "MineRefusedError"
    }
}

// The tile was not the flag's, or held a trap already: the trap stays in the hand.
export class TrapRefusedError extends Error {
    constructor(options?: ErrorOptions) {
        super("a trap goes only on a tile of your flag with no trap", options)
        this.name = "TrapRefusedError"
    }
}

// A rally the caller called is still on: the rally stays in the hand.
export class RallyRefusedError extends Error {
    constructor(options?: ErrorOptions) {
        super("a rally of yours is still on", options)
        this.name = "RallyRefusedError"
    }
}

export class BankFullError extends Error {
    constructor(options?: ErrorOptions) {
        super("the click bank is already full", options)
        this.name = "BankFullError"
    }
}

// The rules in force hold bombs off: the bomb stays held.
export class BombRefusedError extends Error {
    constructor(options?: ErrorOptions) {
        super("bombs are off", options)
        this.name = "BombRefusedError"
    }
}

// One error on purpose: telling the reasons apart would help a script guessing tokens.
export class BonusLostError extends Error {
    constructor(options?: ErrorOptions) {
        super("the bonus could not be claimed", options)
        this.name = "BonusLostError"
    }
}

export class RateLimitedError extends Error {
    constructor(options?: {cause?: unknown}) {
        super("too many clicks", options)
        this.name = "RateLimitedError"
    }
}

// The rules in force freeze the map: it takes no play until they change.
export class FrozenError extends Error {
    constructor(options?: {cause?: unknown}) {
        super("the map is frozen", options)
        this.name = "FrozenError"
    }
}

// The front moved after the local hit test and before the server could debit it.
export class OccupationChangedError extends Error {
    readonly advance?: VoidAdvance
    constructor(options?: {cause?: unknown, advance?: VoidAdvance}) {
        super("the occupied area changed", options)
        this.name = "OccupationChangedError"
        this.advance = options?.advance
    }
}

// While the reach plays, a tile next to none of the flag's land and at the far end of no bridge from it.
export class OutOfReachError extends Error {
    constructor(options?: {cause?: unknown}) {
        super("the tile is out of the flag's reach", options)
        this.name = "OutOfReachError"
    }
}

export class VPNBlockedError extends Error {
    constructor(options?: {cause?: unknown}) {
        super("clicks from VPN addresses are refused", options)
        this.name = "VPNBlockedError"
    }
}

export class BannedError extends Error {
    readonly until: number

    constructor(until: number, options?: {cause?: unknown}) {
        super("the account or its network is banned", options)
        this.name = "BannedError"
        this.until = until
    }
}
