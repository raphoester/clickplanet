import {
    AllegianceLockedError,
    AllegianceSource,
    BankFullError,
    BannedError,
    BombDrop,
    Bomber,
    BonusHandlers,
    BonusListener,
    BonusLostError,
    BoxCatcher,
    BoxOffer,
    ChargesRefresher,
    GrantRulesRefresher,
    ClaimedBonus,
    Counts,
    Enclosure,
    Fortification,
    GlobePoint,
    Ownerships,
    OwnershipsGetter,
    QuizMaster,
    RateLimitedError,
    Refiller,
    Shielder,
    ShieldRefusedError,
    TileClicker,
    LandmassHolder,
    LandmassReader,
    LandmassState,
    ProvinceFortification,
    ProvinceReader,
    ProvinceState,
    MapVersion,
    TileHolder,
    TileHolders,
    TileRange,
    Update,
    UpdatesListener,
    FrozenError,
    Infector,
    VirusRefusedError,
    VirusSpread,
    Miner,
    Rallier,
    RallyRefusedError,
    MineBlast,
    MineRefusedError,
    TrapRefusedError,
    Trapper,
    MoveOffer,
    MoveOfferSource,
    ArenaFinishSource,
    MoveStatus,
} from "./backend.ts";
import {
    ALL_OFF, BonusReward, BonusRules, canUpgradeStorage, chargeOff, Charges, NO_CHARGES, StorageKind, storageLevel, storageLimit, Switches,
} from "../domain/bonus.ts";
import type {Board} from "@clickplanet/globe/domain/board.ts";
import {BoardScale, scaledLength, scaleOf} from "@clickplanet/globe/domain/boardScale.ts";
import type {BoardChanges} from "./boards.ts";
import type {Cut} from "./fakeTally.ts";
import {QuizOffer, QuizOutcome, QuizQuestion} from "../domain/quiz.ts";
import {Allegiance, lockOf} from "../domain/allegiance.ts";
import {ClickBudget, ClickBudgetSource, ClickPrice, now as budgetNow, SharedBy} from "./clickBudget.ts";
import {v4 as UUIDv4} from 'uuid';
import {Countries} from "../domain/countries.ts";
import {nearestTile, tilesWithin, WAVE_SPEED} from "@clickplanet/globe/domain/blast.ts";
import {clickCostOf, Rallies, Rally} from "../domain/rallies.ts";
import {FakeFortresses} from "./fakeFortresses.ts";
import {Landmasses} from "@clickplanet/globe/domain/landmasses.ts";
import {FakeTally} from "./fakeTally.ts";
import {FAKE_TAKERS, FAKE_YOU} from "./fakeAccounts.ts";

const CLICKS_PER_SECOND = 0.2
const CLICK_BURST = 60

const FLAG_CHANGE_EVERY_MS = 60 * 60 * 1000

const TOLL_STEPS = [
    {share: 0.10, slowdown: 1.5},
    {share: 0.20, slowdown: 2.5},
    {share: 0.30, slowdown: 4},
]

const BONUS_EVERY_MS = 20_000
const BONUS_OFFER_TTL_MS = 15_000
// A hand holds one refill and one virus, as on the server; two bombs, so the fake shows a stack of them too.
const REFILLS = 1
const BOMBS = 2
const VIRUSES = 1
const SPREAD_CLICKS = 8
const SPREAD_PER_BOX = 4
const ENCLOSURES = 3
const ENCLOSURES_PER_BOX = 3
const MINES = 3
const MINES_PER_BOX = 2
const MINE_RINGS = 2
const TRAPS = 3
const TRAPS_PER_BOX = 2
const TRAP_CLICKS = 10
const RALLIES = 3
// The server's 18 tile spacings of earth-1, and 3 minutes; a click inside takes half of one.
const RALLY_RADIUS = 18 * 0.004
const RALLY_LASTS_MS = 180_000
const RALLY_COST = 0.5
const SHIELDS = 60

// Where a hand holds each kind, and how many it holds at most.
const HANDS = {
    refill: ["refills", REFILLS],
    bomb: ["bombs", BOMBS],
    spreadClicks: ["spreadClicksLeft", SPREAD_CLICKS],
    encloseClicks: ["enclosures", ENCLOSURES],
    shields: ["shields", SHIELDS],
    virus: ["viruses", VIRUSES],
    mine: ["mines", MINES],
    rally: ["rallies", RALLIES],
    trap: ["traps", TRAPS],
} as const satisfies Record<BonusReward["kind"], readonly [keyof Charges, number]>
const SHIELDS_MIN_PER_BOX = 5
const SHIELDS_PER_BOX = 20
const TILE_SHIELDS = 10
const BONUS_KINDS: BonusReward["kind"][] = [
    "refill", "refill", "refill", "refill", "refill",
    "spreadClicks", "spreadClicks",
    "bomb",
    "encloseClicks", "encloseClicks",
    "shields", "shields",
]

// On earth-1, as the server's 8 rings; each fake length is as many spacings of the board the fake plays (lengthsOf).
const BOMB_RADIUS = 0.032

const SEA_REACH = 0.004

// A ring of earth-1's tiles is 0.004 wide on the globe of radius 1.
const SPREAD_RING = 0.004

// As the server's charges.bomb.tsunami: 16 rings, 4 tiles deep, 2 bombs' work.
const WAVE_RINGS = 16
const WAVE_DEPTH = 4
const WAVE_CAP = 116

type Lengths = {bombRadius: number, seaReach: number, spreadRing: number, rallyRadius: number, waveReach: number}

function lengthsOf(scale: BoardScale): Lengths {
    return {
        bombRadius: scaledLength(BOMB_RADIUS, scale),
        seaReach: scaledLength(SEA_REACH, scale),
        spreadRing: scaledLength(SPREAD_RING, scale),
        rallyRadius: scaledLength(RALLY_RADIUS, scale),
        waveReach: scaledLength(WAVE_RINGS * SPREAD_RING, scale),
    }
}

const QUIZ_EVERY_MS = 30_000
const QUIZ_OFFER_TTL_MS = 25_000
const QUIZ_ANSWER_MS = 5_000
const FAKE_REWARD_DELAY_MS = 600

const FAKE_QUIZZES: {subject: string, text: string, choices: string[], correct: number}[] = [
    {subject: "ee", text: "What is the capital of Estonia?", choices: ["Riga", "Tallinn", "Vilnius"], correct: 1},
    {subject: "np", text: "Which of these shares a border with Nepal?", choices: ["China", "Pakistan", "Myanmar"], correct: 0},
    {subject: "br", text: "How is the capital of Brazil spelled?", choices: ["Brazilia", "Brasilia City", "Brasília"], correct: 2},
]

const BOT_BOMB_EVERY_MS = 25_000
const MAP_READ_SLICE_MS = 8

const BOT_CLICKS_PER_SECOND = 4
// One of the named players takes a tile this often, each in turn.
const WALKER_CLICK_EVERY_MS = 400
// A player of the crowd takes a tile this often, each in turn: 50 players click every 2 seconds each.
const CROWD_CLICK_EVERY_MS = 40
const ENCLOSE_MAX_TILES = 25
// Faster than the server's 20 s, so a virus can be watched in the fake.
const VIRUS_EVERY_MS = 4_000
const VIRUS_INFECTIONS = 32
const LINKED_MULTIPLIER = 2

const rulesOf = ({bombRadius, rallyRadius, waveReach}: Lengths): BonusRules => ({
    blastRadius: bombRadius,
    enclosureMaxTiles: ENCLOSE_MAX_TILES,
    spreadClicks: SPREAD_CLICKS,
    spreadStorageLimits: [1250, 2500, 3750].map(bps => SPREAD_CLICKS + Math.floor(SPREAD_CLICKS * bps / 10_000)),
    shieldStorageLimits: [500, 1000, 1500].map(bps => SHIELDS + Math.floor(SHIELDS * bps / 10_000)),
    enclosures: ENCLOSURES,
    shields: SHIELDS,
    tileShields: TILE_SHIELDS,
    toll: TOLL_STEPS,
    signInRefill: true,
    enclosuresUnlimited: false,
    reach: false,
    knockOut: false,
    capitalShieldsFixed: false,
    bombsOff: false,
    spreadUnlimited: false,
    enclosuresOff: false,
    spreadOff: false,
    ralliesOff: false,
    refillsOff: false,
    shieldsOff: false,
    virusesOff: false,
    minesOff: false,
    trapsOff: false,
    virusInfections: VIRUS_INFECTIONS,
    refills: REFILLS,
    bombs: BOMBS,
    viruses: VIRUSES,
    gatesOn: false,
    openKinds: ["refill", "spreadClicks", "shields"],
    mines: MINES,
    mineRings: MINE_RINGS,
    rallies: RALLIES,
    rallyRadius,
    rallyLastsMs: RALLY_LASTS_MS,
    rallyCost: RALLY_COST,
    traps: TRAPS,
    trapClicks: TRAP_CLICKS,
    wavesOff: false,
    waveReach,
    waveDepth: WAVE_DEPTH,
})

export type FakeBackendOptions = {
    // The board the fake plays, which its GetMap and its stream's opening name: earth-1.
    board: Board
    // What the page does with the board an answer names; with none, every answer is drawn.
    boards?: BoardChanges
    tilePositions?: () => Promise<Float32Array>
    // The borders blob's tile → landmass table: the map's tiles, what each flag holds of each landmass, and fortifying.
    // The board's landmasses, and its provinces: its landmasses again on a board with no provinces file.
    landmasses: () => Promise<{landmasses: Cut, provinces: Cut}>
}

type WorldTimer = {
    tick: () => void
    ms: number
    handle?: ReturnType<typeof setTimeout>
    onClose?: () => void
}

export class FakeBackend implements TileClicker, OwnershipsGetter, UpdatesListener, ClickBudgetSource, BonusListener, BoxCatcher, QuizMaster, Bomber, Refiller, Shielder, Infector, Miner, Trapper, Rallier, AllegianceSource, MoveOfferSource, ArenaFinishSource, ChargesRefresher, GrantRulesRefresher, TileHolders, LandmassReader, ProvinceReader {
    private tileBindings: Map<number, string> = new Map()
    private holders: Map<number, TileHolder> = new Map()
    private readonly fortifications = new Map<number, ProvinceFortification>()
    private landmasses: Landmasses | undefined
    private tileCount = 0
    private tally: FakeTally | undefined
    private readonly ready: Promise<void>
    private readonly epoch = Math.floor(Date.now() / 1000)
    private seq = 0
    private readonly openingCallbacks = new Map<string, (version: MapVersion) => void>()
    private readonly holdingsCallbacks = new Map<string, (change: Counts) => void>()
    private budgetCountry = ""
    private updateListeners: Map<string, (update: Update) => void> = new Map()
    private pendingUpdates: Update[] = []
    private updateBatchCallbacks: Map<string, (update: Update[]) => void> = new Map()
    private budgetCallbacks: Map<string, (budget: ClickBudget) => void> = new Map()
    private bonusCallbacks: Map<string, BonusHandlers> = new Map()
    private boxCallbacks: Map<string, (offer: BoxOffer) => void> = new Map()
    private bombCallbacks: Map<string, (drop: BombDrop) => void> = new Map()
    private quizCallbacks: Map<string, (offer: QuizOffer) => void> = new Map()
    private rewardCallbacks: Map<string, (reward: BonusReward) => void> = new Map()
    private fortificationCallbacks: Map<string, (fortification: Fortification) => void> = new Map()
    private shields: Map<number, number> = new Map()
    private readonly viruses = new Map<string, {flag: string, victim: string, infected: number[], infections: number}>()
    // Each mine's tile, and its flag.
    private readonly mines = new Map<number, string>()
    // Each trap's flag, by tile.
    private readonly traps = new Map<number, string>()
    private readonly rallies = new Rallies()
    private fortresses: FakeFortresses | undefined

    private charges: Charges = NO_CHARGES
    private allegiance: Allegiance | undefined
    private readonly allegianceCallbacks = new Map<string, (allegiance: Allegiance | undefined) => void>()
    private moveOffer: MoveOffer | undefined
    private moved = false
    private readonly moveOfferCallbacks = new Map<string, (status: MoveStatus | undefined) => void>()
    private readonly finishCallbacks = new Map<string, (arenaId: string) => void>()
    private readonly moveCallbacks = new Map<string, (moved: {countryId: string, tiles: number}) => void>()
    private positions: Promise<Float32Array> | undefined
    private readonly tilePositions: (() => Promise<Float32Array>) | undefined

    private offered: BoxOffer | undefined

    private quiz: {token: string, expiresAt: number, asked: typeof FAKE_QUIZZES[number], deadline?: number} | undefined

    private readonly timers = new Set<WorldTimer>()
    private stopCrowd?: () => void
    private crowdVersion = 0
    private sleeping?: Promise<void>
    private wake?: () => void
    private generation = 0
    private closed = false
    private tokens = CLICK_BURST
    // What the last click took, as the server's answer says.
    private spent = 1
    private lastRefillMs = Date.now()
    private pace = 1
    private tempo = 1
    private sharedWith: SharedBy | undefined
    private frozen = false
    private finished = false
    private fast = false
    private flagsLocked = false
    // The flags closed, as the fake flags module says: none plays, but a lock of the rules keeps the one held playable.
    private closedFlags: ReadonlySet<string> = new Set()
    private shapesClose = true
    private spreadRings = 1

    private readonly board: string
    private readonly boards: BoardChanges | undefined
    private readonly lengths: Lengths
    private rules: BonusRules
    private bannedUntil: number | undefined

    constructor(batchUpdateDurationMs: number, options: FakeBackendOptions) {
        this.board = options.board.name
        this.boards = options.boards
        this.lengths = lengthsOf(scaleOf(options.board))
        this.rules = rulesOf(this.lengths)
        this.tilePositions = options.tilePositions
        this.ready = options.landmasses().then(async ({landmasses, provinces}) => {
            while (this.sleeping) await this.sleeping
            if (this.closed) return
            const {assignment, count} = landmasses
            const initialOwner = "fr"
            const tally = new FakeTally(landmasses, provinces, initialOwner)
            for (let tile = 1; tile <= assignment.length; tile++) this.tileBindings.set(tile, initialOwner)
            this.tally = tally
            this.tileCount = assignment.length
            this.landmasses = new Landmasses(assignment, count)
            this.fortresses = new FakeFortresses(provinces, tally, (tile) => this.tileBindings.get(tile))
        })

        this.listenForUpdates((update) => {
            this.pendingUpdates.push(update)
        })

        this.schedule(batchUpdateDurationMs, () => this.flushUpdates())

        this.schedule(BONUS_EVERY_MS, () => this.offerBox())

        this.schedule(QUIZ_EVERY_MS, () => {
            if (!this.quiz) this.offerQuiz()
        })

        const codes = [...Countries.keys()]

        if (this.tilePositions) {
            this.schedule(BOT_BOMB_EVERY_MS, () => {
                if (this.tileCount === 0) return
                const tile = Math.floor(Math.random() * this.tileCount) + 1
                void this.botBomb(tile, codes[Math.floor(Math.random() * codes.length)])
            })
        }

        const runs = codes.map(() => ({tile: Math.floor(Math.random() * 2 ** 30), gap: 1 + Math.floor(Math.random() * 100)}))
        this.schedule(1000 / BOT_CLICKS_PER_SECOND, () => {
            if (this.tileCount === 0) return
            const index = Math.floor(Math.random() * codes.length)
            const run = runs[index]
            run.tile = (run.tile + run.gap) % this.tileCount + 1
            this.applyClick(run.tile, codes[index], true, undefined, false)
        })

        // The named players, each taking the tiles of one place one after another for its flag: their tags stay where
        // they play, as a real player's do.
        const walkers = FAKE_TAKERS.filter((account) => account !== "").map((by, index) => ({
            by, flag: codes[(index * 37) % codes.length], tile: Math.floor(Math.random() * 2 ** 30),
        }))
        let turn = 0
        this.schedule(WALKER_CLICK_EVERY_MS, () => {
            if (this.tileCount === 0) return
            const walker = walkers[turn++ % walkers.length]
            walker.tile = walker.tile % this.tileCount + 1
            this.applyClick(walker.tile, walker.flag, true, walker.by)
        })
    }

    // Keep the simulation state, including walkers and active infections, but
    // run no timers behind a match. Restart at normal cadence without catch-up.
    public sleepWorld(asleep: boolean) {
        if (this.closed || asleep === !!this.sleeping) return
        if (asleep) {
            this.generation++
            this.sleeping = new Promise(resolve => { this.wake = resolve })
            for (const timer of this.timers) {
                clearTimeout(timer.handle)
                timer.handle = undefined
            }
        } else {
            this.resumeWaiting()
            if (this.quiz && (this.quiz.deadline ?? this.quiz.expiresAt) < budgetNow()) this.quiz = undefined
            for (const timer of this.timers) timer.handle = setTimeout(timer.tick, timer.ms)
            // A match can now interrupt a map read between batches. As on the live
            // stream, an opening lets the globe request just the missing ranges.
            if (this.openingCallbacks.size && !this.boards?.opened(this.board)) {
                this.flushUpdates()
                const version = this.version()
                this.openingCallbacks.forEach(callback => callback(version))
            }
        }
    }

    private resumeWaiting() {
        this.sleeping = undefined
        this.wake?.()
        this.wake = undefined
    }

    private schedule(ms: number, run: () => void, mode: "repeat" | "once" = "repeat", onClose?: () => void) {
        const timer: WorldTimer = {
            ms, onClose, tick: () => {
                if (mode === "once") this.timers.delete(timer)
                else timer.handle = setTimeout(timer.tick, ms)
                run()
            },
        }
        if (this.closed) onClose?.()
        else {
            this.timers.add(timer)
            if (!this.sleeping) timer.handle = setTimeout(timer.tick, ms)
        }
        return () => {
            clearTimeout(timer.handle)
            this.timers.delete(timer)
        }
    }

    private version(): MapVersion {
        return {epoch: this.epoch, seq: this.seq}
    }

    private write(): MapVersion {
        this.seq++
        return this.version()
    }

    // The updates go out first, then the counts they moved, as the server's tick would.
    private flushUpdates() {
        if (this.sleeping || this.closed) return
        if (this.pendingUpdates.length > 0) {
            const updates = this.pendingUpdates
            this.pendingUpdates = []
            this.updateBatchCallbacks.forEach(callback => callback(updates))
        }
        const change = this.tally?.changes(this.version())
        if (change) this.holdingsCallbacks.forEach(callback => callback(change))
    }

    public close() {
        this.closed = true
        this.generation++
        this.resumeWaiting()
        for (const timer of this.timers) {
            clearTimeout(timer.handle)
            timer.onClose?.()
        }
        this.timers.clear()
        this.stopCrowd = undefined
        this.updateListeners.clear()
        this.updateBatchCallbacks.clear()
        this.budgetCallbacks.clear()
        this.bombCallbacks.clear()
    }

    public async clickTile(tileId: number, countryId: string, switches: Switches = ALL_OFF) {
        while (this.sleeping) await this.sleeping
        if (this.closed) return
        if (switches.spread && switches.enclose) throw new Error("spread and enclose switched on together")
        this.refuseBanned()
        if (this.frozen) throw new FrozenError()
        countryId = this.play(countryId)

        const cost = this.tilePositions
            ? clickCostOf(tileId, countryId, this.rallies.on(budgetNow()), await this.positionsWhenAwake(), this.rules.rallyCost)
            : 1
        if (this.closed) return
        const allowed = this.allow(countryId, cost)
        this.reportBudget()

        if (!allowed) throw new RateLimitedError()
        this.lastClicked = tileId
        this.applyClick(tileId, countryId, true, FAKE_YOU)
        if (switches.enclose && this.shapesClose) this.pretendToEnclose(tileId, countryId)
        if (switches.spread) this.announceBonusClick(tileId, countryId)
    }

    private announceBonusClick(tileId: number, countryId: string) {
        if (this.rules.spreadOff) return
        if (this.rules.spreadUnlimited) {
            void this.botSpread(tileId, countryId)
            return
        }
        if (this.charges.spreadClicksLeft > 0) {
            this.hold({...this.charges, spreadClicksLeft: this.charges.spreadClicksLeft - 1})
            void this.botSpread(tileId, countryId)
        }
    }

    public async refreshCharges(): Promise<void> {
        this.hold(this.charges)
    }

    private hold(charges: Charges) {
        this.charges = charges
        this.bonusCallbacks.forEach(handlers => handlers.onCharges(charges))
    }

    private grant(kind: BonusReward["kind"]): ClaimedBonus {
        const held = this.charges
        switch (kind) {
            case "refill": {
                const refills = Math.min(held.refills + 1, REFILLS)
                this.hold({...held, refills})
                return {reward: rewardOfKind(this.lengths, kind, refills - held.refills), charges: this.charges}
            }
            case "bomb": {
                const bombs = Math.min(held.bombs + 1, BOMBS)
                this.hold({...held, bombs})
                return {reward: rewardOfKind(this.lengths, kind, bombs - held.bombs), charges: this.charges}
            }
            case "encloseClicks": {
                const enclosures = Math.min(held.enclosures + drawUpTo(ENCLOSURES_PER_BOX), ENCLOSURES)
                this.hold({...held, enclosures})
                return {reward: rewardOfKind(this.lengths, kind, enclosures - held.enclosures), charges: this.charges}
            }
            case "spreadClicks": {
                const kept = this.grantCharges(kind, drawUpTo(SPREAD_PER_BOX))
                return {reward: rewardOfKind(this.lengths, kind, kept), charges: this.charges}
            }
            case "shields": {
                const kept = this.grantCharges(kind, drawBetween(SHIELDS_MIN_PER_BOX, SHIELDS_PER_BOX))
                return {reward: rewardOfKind(this.lengths, kind, kept), charges: this.charges}
            }
            case "virus": {
                const viruses = Math.min(held.viruses + 1, VIRUSES)
                this.hold({...held, viruses})
                return {reward: rewardOfKind(this.lengths, kind, viruses - held.viruses), charges: this.charges}
            }
            case "mine": {
                const mines = Math.min(held.mines + drawUpTo(MINES_PER_BOX), MINES)
                this.hold({...held, mines})
                return {reward: rewardOfKind(this.lengths, kind, mines - held.mines), charges: this.charges}
            }
            case "rally": {
                const rallies = this.rules.ralliesOff ? held.rallies : Math.min(held.rallies + 1, RALLIES)
                this.hold({...held, rallies})
                return {reward: rewardOfKind(this.lengths, kind, rallies - held.rallies), charges: this.charges}
            }
            case "trap": {
                const traps = Math.min(held.traps + drawUpTo(TRAPS_PER_BOX), TRAPS)
                this.hold({...held, traps})
                return {reward: rewardOfKind(this.lengths, kind, traps - held.traps), charges: this.charges}
            }
        }
    }

    public async useRefill(): Promise<void> {
        if (this.charges.refills === 0) throw new BonusLostError()

        this.refill()
        if (this.tokens >= CLICK_BURST) throw new BankFullError()

        this.tokens = CLICK_BURST
        this.hold({...this.charges, refills: this.charges.refills - 1})
        this.reportBudget()
    }

    public async botSpread(tile: number, countryId: string) {
        if (!this.tilePositions) return
        const positions = await this.positionsWhenAwake()
        if (this.closed) return

        const reach = (this.spreadRings + 0.3) * this.lengths.spreadRing
        const spread = tilesWithin(positions, tile, reach).filter(id => id !== tile)
        this.applyClick(tile, countryId)
        spread.forEach(id => this.applyClick(id, countryId, false))
        this.bonusCallbacks.forEach(handlers => handlers.onSpread({countryId, tile, spread}))
    }

    public expandCapacity(kind: StorageKind, level: number): boolean {
        if (!canUpgradeStorage(this.charges, this.rules, kind, level)) return false
        const field = kind === "shields" ? "shieldStorageLevel" : "spreadStorageLevel"
        this.hold({...this.charges, [field]: level})
        return true
    }

    // quantity charges of a kind, as a purchase's grant: capped at the hand's size. Answers how many were kept.
    public grantCharges(kind: BonusReward["kind"], quantity: number): number {
        if (chargeOff(kind, this.rules)) return 0
        const [field, base] = HANDS[kind]
        const upgraded = kind === "shields" || (kind === "spreadClicks" && !this.rules.spreadUnlimited)
        const size = upgraded ? storageLimit(this.rules, kind, storageLevel(this.charges, kind)) : base
        const held = this.charges[field]
        const kept = Math.max(0, Math.min(held + quantity, size) - held)
        this.hold({...this.charges, [field]: held + kept})
        return kept
    }

    public grantBonus(kind: Exclude<BonusReward["kind"], "bomb">): ClaimedBonus {
        return this.grant(kind)
    }

    private pretendToEnclose(tileId: number, countryId: string) {
        const unlimited = this.rules.enclosuresUnlimited
        if (this.rules.enclosuresOff || (!unlimited && this.charges.enclosures === 0)) return

        const wall = [0, 1, 2, 3, 4, 5].map(step => tileId + step).filter(id => id <= this.tileCount)
        const inside = [6, 7, 8].map(step => tileId + step).filter(id => id <= this.tileCount)
        const filled: number[] = []
        const struck: {tile: number, shields: number}[] = []
        for (const id of inside) {
            const owner = this.tileBindings.get(id)
            if (owner === countryId) continue
            filled.push(id)
            const left = owner === undefined ? undefined : this.strike(id)
            if (left !== undefined) {
                struck.push({tile: id, shields: left})
                continue
            }
            this.tileBindings.set(id, countryId)
            this.holders.set(id, {accountId: FAKE_YOU, countryCode: countryId, takenAt: Date.now()})
            this.shields.delete(id)
            this.tally?.moved(id, owner, countryId)
            this.trip(id, countryId)
        }

        if (!unlimited) this.hold({...this.charges, enclosures: this.charges.enclosures - 1})

        const enclosure: Enclosure = {countryId, closingTile: tileId, wall, filled, struck, version: this.write(), yours: true}
        this.flushUpdates()
        this.bonusCallbacks.forEach(handlers => handlers.onEnclosed(enclosure))
    }

    public watchClickBudget(callback: (budget: ClickBudget) => void): () => void {
        const id = UUIDv4()
        this.budgetCallbacks.set(id, callback)
        callback(this.budget())
        return () => this.budgetCallbacks.delete(id)
    }

    private reportBudget() {
        const budget = this.budget()
        this.budgetCallbacks.forEach(callback => callback(budget))
    }

    public unlockFlag(): void {
        if (this.allegiance) this.holdAllegiance(this.heldAs(this.allegiance.countryId))
    }

    // The rules in force lock the flags, as a battle's set may: no flag held changes, a first one is still taken.
    public lockFlags(locked: boolean): void {
        this.flagsLocked = locked
        if (this.allegiance) this.holdAllegiance(this.heldAs(this.allegiance.countryId, this.allegiance.changeableAt))
    }

    public closeFlags(closed: ReadonlySet<string>): void {
        this.closedFlags = closed
        if (this.allegiance) this.holdAllegiance(this.heldAs(this.allegiance.countryId, this.allegiance.changeableAt))
    }

    // As GetAllegiance answers it: a closed flag the rules do not lock is closed, and holds the account to no wait.
    private heldAs(countryId: string, changeableAt?: number): Allegiance {
        const closed = this.closedFlags.has(countryId) && !this.flagsLocked
        const allegiance: Allegiance = {countryId}
        if (changeableAt !== undefined && !closed) allegiance.changeableAt = changeableAt
        if (this.flagsLocked) allegiance.locked = true
        if (closed) allegiance.closed = true
        return allegiance
    }

    private refuseClosed(countryId: string): void {
        if (this.closedFlags.has(countryId) && !this.flagsLocked) throw new Error(`no flag ${countryId} plays: it is closed`)
    }

    public listenForAllegiance(callback: (allegiance: Allegiance | undefined) => void): () => void {
        const id = UUIDv4()
        this.allegianceCallbacks.set(id, callback)
        callback(this.allegiance)
        return () => this.allegianceCallbacks.delete(id)
    }

    public async refreshAllegiance(): Promise<void> {
        const held = this.allegiance
        this.allegianceCallbacks.forEach(callback => callback(held))
    }

    public async pledgeAllegiance(countryId: string): Promise<void> {
        this.pledge(countryId)
    }

    public async claimFlag(): Promise<void> {
        if (!this.allegiance && this.budgetCountry) this.pledge(this.budgetCountry)
    }

    // As the server: a play is for the flag held, whatever flag the page asked; with none held, the one asked is pledged.
    private play(asked: string): string {
        const flag = this.allegiance?.countryId ?? asked
        this.refuseClosed(flag)
        if (!this.allegiance) this.holdAllegiance(this.heldAs(flag))
        return flag
    }

    private pledge(countryId: string): void {
        const held = this.allegiance
        if (held?.countryId === countryId) return
        this.refuseClosed(countryId)
        if (held && lockOf(held, Date.now())) throw new AllegianceLockedError(held)

        this.holdAllegiance(this.heldAs(countryId, held && !held.closed ? Date.now() + FLAG_CHANGE_EVERY_MS : undefined))
    }

    private holdAllegiance(allegiance: Allegiance): void {
        this.allegiance = allegiance
        this.allegianceCallbacks.forEach(callback => callback(allegiance))
        const mines = this.minefield()
        const traps = this.trapline()
        this.bonusCallbacks.forEach(handlers => {
            handlers.onMines(mines)
            handlers.onTraps(traps)
        })
    }

    private trapline() {
        const flag = this.allegiance?.countryId ?? ""
        const tiles = [...this.traps].filter(([, trap]) => trap === flag).map(([tile]) => tile)
        return {countryId: flag, tiles, version: this.version()}
    }

    private minefield() {
        const flag = this.allegiance?.countryId ?? ""
        const tiles = [...this.mines].filter(([, mine]) => mine === flag).map(([tile]) => tile)
        return {countryId: flag, tiles, version: this.version()}
    }

    public async layMine(tileId: number, countryId: string): Promise<void> {
        this.refuseBanned()
        if (this.frozen) throw new FrozenError()
        countryId = this.play(countryId)
        if (this.charges.mines === 0) throw new BonusLostError()
        if (this.tileBindings.get(tileId) !== countryId || this.mines.has(tileId)) throw new MineRefusedError()

        this.hold({...this.charges, mines: this.charges.mines - 1})
        this.mines.set(tileId, countryId)
        const laid = {countryId, tile: tileId, version: this.version()}
        this.bonusCallbacks.forEach(handlers => handlers.onMineLaid(laid))
    }

    public async layTrap(tileId: number, countryId: string): Promise<void> {
        this.refuseBanned()
        if (this.frozen) throw new FrozenError()
        countryId = this.play(countryId)
        if (this.charges.traps === 0) throw new BonusLostError()
        if (this.tileBindings.get(tileId) !== countryId || this.traps.has(tileId)) throw new TrapRefusedError()

        this.hold({...this.charges, traps: this.charges.traps - 1})
        this.traps.set(tileId, countryId)
        const laid = {countryId, tile: tileId, version: this.version()}
        this.bonusCallbacks.forEach(handlers => handlers.onTrapLaid(laid))
    }

    // An enemy takes one of the page's flag's traps, so the snap can be watched: the clicks are the enemy's.
    public tripTrap(): boolean {
        const flag = this.allegiance?.countryId
        const trapped = [...this.traps].find(([, trap]) => trap === flag)
        if (!trapped) return false
        this.applyClick(trapped[0], flag === "de" ? "fr" : "de")
        return true
    }

    // Another flag lays a trap on one of its tiles, which the page does not see: the page's take of it costs its bank.
    public enemyTrap(): number | undefined {
        const flag = this.allegiance?.countryId
        const tile = [...this.tileBindings].find(([id, owner]) => owner !== flag && !this.traps.has(id))
        if (!tile) return undefined
        this.traps.set(tile[0], tile[1])
        return tile[0]
    }

    // One on at a time: the fake's player is the only caller it knows.
    public async callRally(point: GlobePoint, countryId: string): Promise<Rally> {
        this.refuseBanned()
        if (this.frozen) throw new FrozenError()
        countryId = this.play(countryId)
        if (this.rules.ralliesOff) throw new Error("rallies are off: the rally stays held")
        if (this.charges.rallies === 0) throw new BonusLostError()
        const now = budgetNow()
        if (this.rallies.on(now).some((rally) => rally.accountId === FAKE_YOU)) throw new RallyRefusedError()

        this.hold({...this.charges, rallies: this.charges.rallies - 1})
        return this.tellRally({
            id: UUIDv4(), accountId: FAKE_YOU, countryId, centre: point, radius: this.lengths.rallyRadius, endsAt: now + RALLY_LASTS_MS,
        })
    }

    private tellRally(rally: Rally): Rally {
        this.rallies.keep(rally)
        this.bonusCallbacks.forEach(handlers => handlers.onRallyCalled(rally))
        return rally
    }

    // Another flag calls a rally on the page's flag's land, so the other flags' rings can be watched.
    public async callEnemyRally(): Promise<boolean> {
        const flag = this.allegiance?.countryId
        const tile = [...this.tileBindings].find(([, owner]) => owner === flag)?.[0] ?? (this.tileCount > 0 ? 1 : undefined)
        if (tile === undefined) return false
        const positions = await this.positionsWhenAwake()
        if (this.closed) return false
        const at = (tile - 1) * 3
        this.tellRally({
            id: UUIDv4(), accountId: FAKE_TAKERS[1], countryId: flag === "de" ? "fr" : "de",
            centre: {x: positions[at], y: positions[at + 1], z: positions[at + 2]}, radius: this.lengths.rallyRadius,
            endsAt: budgetNow() + RALLY_LASTS_MS,
        })
        return true
    }

    // An enemy takes one of the page's flag's mines, so it can be watched going off.
    public tripMine(): boolean {
        const flag = this.allegiance?.countryId
        const mined = [...this.mines].find(([, mine]) => mine === flag)
        if (!mined) return false
        this.applyClick(mined[0], flag === "de" ? "fr" : "de")
        return true
    }

    // A take by another flag sets the tile's mine off once the take is told, or springs its trap: the page pays for its
    // own take, down to minus one bank.
    private trip(tile: number, taker: string, by: string = FAKE_YOU) {
        this.spring(tile, taker, by)
        const flag = this.mines.get(tile)
        if (flag === undefined || flag === taker) return
        this.mines.delete(tile)
        this.schedule(0, () => void this.detonate(tile, flag), "once")
    }

    private spring(tile: number, taker: string, by: string) {
        const flag = this.traps.get(tile)
        if (flag === undefined || flag === taker) return
        this.traps.delete(tile)
        const yours = by === FAKE_YOU
        let clicks = this.rules.trapClicks
        if (yours) {
            this.refill()
            const before = this.tokens
            this.tokens = Math.min(this.tokens, Math.max(this.tokens - clicks, -CLICK_BURST))
            clicks = before - this.tokens
            this.reportBudget()
        }
        const sprung = {tile, countryId: flag, clicks, yours}
        this.schedule(0, () => this.bonusCallbacks.forEach(handlers => handlers.onTrapSprung(sprung)), "once")
    }

    // Each blast takes its tile and the rings around it for its flag, but the flag's own; a shielded tile loses one shield
    // instead. Every mine it reaches goes off after it.
    private async detonate(tile: number, flag: string) {
        const positions = await this.positionsWhenAwake()
        if (this.closed) return
        const waiting = [{tile, flag}]
        const blasts: MineBlast[] = []
        for (let mine = waiting.shift(); mine; mine = waiting.shift()) {
            const reach = (MINE_RINGS + 0.3) * this.lengths.spreadRing
            const disc = [mine.tile, ...tilesWithin(positions, mine.tile, reach).filter((each) => each !== mine.tile)]
            const taken: number[] = []
            const struck: {tile: number, shields: number}[] = []
            for (const each of disc) {
                const other = this.mines.get(each)
                if (other !== undefined) {
                    this.mines.delete(each)
                    waiting.push({tile: each, flag: other})
                }
                const owner = this.tileBindings.get(each)
                if (owner === mine.flag) continue
                const left = this.strike(each)
                if (left !== undefined) {
                    struck.push({tile: each, shields: left})
                    continue
                }
                this.tileBindings.set(each, mine.flag)
                this.holders.set(each, {accountId: FAKE_YOU, countryCode: mine.flag, takenAt: Date.now()})
                this.tally?.moved(each, owner, mine.flag)
                taken.push(each)
            }
            blasts.push({tile: mine.tile, countryId: mine.flag, taken, struck})
        }
        const version = this.write()
        this.flushUpdates()
        this.bonusCallbacks.forEach(handlers => handlers.onMinesExploded({blasts, version}))
    }

    public ban(minutes = 60): void {
        this.bannedUntil = minutes > 0 ? Date.now() + minutes * 60_000 : undefined
    }

    private refuseBanned() {
        if (this.bannedUntil !== undefined && Date.now() < this.bannedUntil) throw new BannedError(this.bannedUntil)
    }

    public offerMove(countryId: string, tiles = this.tilesHeld().length): MoveOffer {
        this.moveOffer = {countryId, tiles}
        void this.getMoveStatus()
        return this.moveOffer
    }

    private tilesHeld(): number[] {
        return [...this.holders]
            .filter(([tile, holder]) => holder.accountId === FAKE_YOU && this.tileBindings.get(tile) === holder.countryCode)
            .map(([tile]) => tile)
    }

    private status(): MoveStatus {
        const tiles = this.tilesHeld()
        const owners = new Set(tiles.map(tile => this.tileBindings.get(tile)))
        const allHeldFor = owners.size === 1 ? this.tileBindings.get(tiles[0]) : undefined
        const state = this.moved ? "used" : this.flagsLocked || lockOf(this.allegiance, Date.now()) ? "paused"
            : tiles.length === 0 ? "empty" : "available"
        const offer = this.moveOffer
        return {
            state, seasonId: "fake", tiles: tiles.length, allHeldFor, changeableAt: this.allegiance?.changeableAt,
            offer: state === "available" && offer && offer.countryId !== allHeldFor && !this.closedFlags.has(offer.countryId) ? offer : undefined,
        }
    }

    public async getMoveStatus(): Promise<MoveStatus> {
        const status = this.status()
        this.moveOfferCallbacks.forEach(callback => callback(status))
        return status
    }

    public listenForMoveStatus(callback: (status: MoveStatus | undefined) => void): () => void {
        const id = UUIDv4()
        this.moveOfferCallbacks.set(id, callback)
        callback(this.status())
        return () => this.moveOfferCallbacks.delete(id)
    }

    // What the chat's line tells: the page's player moved its tiles.
    public listenForMoves(callback: (moved: {countryId: string, tiles: number}) => void): () => void {
        const id = UUIDv4()
        this.moveCallbacks.set(id, callback)
        return () => this.moveCallbacks.delete(id)
    }

    // Each tile goes to the flag with its shields, as plain updates with no take.
    public async moveTiles(countryId: string, seasonId: string): Promise<void> {
        const status = this.status()
        if (seasonId !== status.seasonId || status.state !== "available" || status.allHeldFor === countryId) throw new Error("move unavailable")
        this.refuseClosed(countryId)
        const moved = this.tilesHeld().filter(tile => this.tileBindings.get(tile) !== countryId)
        this.moved = true
        for (const tile of moved) {
            const prev = this.tileBindings.get(tile)
            this.tileBindings.set(tile, countryId)
            this.holders.set(tile, {accountId: FAKE_YOU, countryCode: countryId, takenAt: Date.now()})
            this.tally?.moved(tile, prev, countryId)
            const version = this.write()
            this.updateListeners.forEach(l => l({
                tile, previousCountry: prev, newCountry: countryId, clicked: false, shields: this.shields.get(tile) ?? 0, version,
            }))
        }
        this.holdAllegiance(this.heldAs(countryId, Date.now() + FLAG_CHANGE_EVERY_MS))
        this.moveOffer = undefined
        void this.getMoveStatus()
        this.moveCallbacks.forEach(callback => callback({countryId, tiles: moved.length}))
    }

    public async keepTiles(countryId: string): Promise<void> {
        if (this.moveOffer?.countryId === countryId) this.moveOffer = undefined
        void this.getMoveStatus()
    }

    public closeShapes(close: boolean): void {
        this.shapesClose = close
    }

    public unlimitEnclosures(on: boolean): void {
        this.rules = {...this.rules, enclosuresUnlimited: on, enclosuresOff: this.rules.enclosuresOff && !on}
        this.bonusCallbacks.forEach(handlers => handlers.onRules(this.rules))
    }

    public turnEnclosuresOff(off: boolean): void {
        this.rules = {...this.rules, enclosuresOff: off, enclosuresUnlimited: this.rules.enclosuresUnlimited && !off}
        this.bonusCallbacks.forEach(handlers => handlers.onRules(this.rules))
    }

    public unlimitSpreads(on: boolean, rings: number): void {
        this.spreadRings = rings
        this.rules = {...this.rules, spreadUnlimited: on, spreadOff: this.rules.spreadOff && !on}
        this.bonusCallbacks.forEach(handlers => handlers.onRules(this.rules))
    }

    public turnRalliesOff(off: boolean): void {
        this.rules = {...this.rules, ralliesOff: off}
        this.bonusCallbacks.forEach(handlers => handlers.onRules(this.rules))
    }

    public turnSpreadsOff(off: boolean): void {
        this.rules = {...this.rules, spreadOff: off, spreadUnlimited: this.rules.spreadUnlimited && !off}
        this.bonusCallbacks.forEach(handlers => handlers.onRules(this.rules))
    }

    // The page's side of the reach alone: the bridges drawn and the front rung. The fake refuses no click out of it.
    public playReach(on: boolean): void {
        this.rules = {...this.rules, reach: on}
        this.bonusCallbacks.forEach(handlers => handlers.onRules(this.rules))
    }

    public playGates(on: boolean): void {
        this.rules = {...this.rules, gatesOn: on}
        this.bonusCallbacks.forEach(handlers => handlers.onRules(this.rules))
    }

    public async refreshGrantRules(): Promise<void> {
        this.bonusCallbacks.forEach(handlers => handlers.onRules(this.rules))
    }

    public setTempo(tempo: number): void {
        this.refill()
        this.tempo = tempo
        this.reportBudget()
    }

    // The rules in force freeze the map, as the schedule's frozen set does: every click is refused.
    public freeze(frozen: boolean): void {
        this.frozen = frozen
        this.reportBudget()
    }

    // The arena finished: the map takes no play until it closes, and every page hears it once.
    public finishArena(arenaId: string): void {
        this.finished = true
        this.freeze(true)
        this.finishCallbacks.forEach((callback) => callback(arenaId))
    }

    public closeArena(): void {
        if (!this.finished) return
        this.finished = false
        this.freeze(false)
    }

    public listenForArenaFinishes(callback: (arenaId: string) => void): () => void {
        const id = UUIDv4()
        this.finishCallbacks.set(id, callback)
        return () => this.finishCallbacks.delete(id)
    }

    public fastStart(on: boolean): void {
        this.refill()
        this.fast = on
        this.reportBudget()
    }

    public shareClicks(sharedWith?: SharedBy): void {
        this.sharedWith = sharedWith
        this.reportBudget()
    }

    public priceFor(countryId: string): void {
        this.budgetCountry = countryId
        this.reportBudget()
    }

    private discount(): ClickBudget["rally"] {
        if (this.spent >= 1) return undefined
        const ends = this.rallies.on(budgetNow()).filter((rally) => rally.countryId === this.budgetCountry).map((rally) => rally.endsAt)
        return ends.length > 0 ? {cost: this.spent, until: Math.max(...ends)} : undefined
    }

    private budget(): ClickBudget {
        this.refill()

        return {
            tokens: this.tokens,
            capacity: CLICK_BURST,
            perSecond: this.perSecond(),
            price: this.price(this.budgetCountry),
            linkedMultiplier: LINKED_MULTIPLIER,
            sharedWith: this.sharedWith,
            frozen: this.frozen,
            fastStart: this.fast,
            rally: this.discount(),
            readAt: budgetNow(),
        }
    }

    private perSecond(): number {
        return CLICKS_PER_SECOND * this.pace * this.tempo * (this.fast ? LINKED_MULTIPLIER : 1)
    }

    private price(countryId: string): ClickPrice {
        const share = this.tileCount > 0 ? (this.tally?.heldBy(countryId) ?? 0) / this.tileCount : 0

        let slowdown = 1
        for (const step of TOLL_STEPS) {
            if (share < step.share) return {slowdown, share, next: step}
            slowdown = step.slowdown
        }

        return {slowdown, share}
    }

    // `named` off keeps the taker out of the update: the scattered bots hold their tiles, and wear no tag on the map.
    private applyClick(
        tileId: number, countryId: string, clicked = true, by = FAKE_TAKERS[tileId % FAKE_TAKERS.length], named = true,
    ) {
        if (tileId < 1 || tileId > this.tileCount) return
        const prev = this.tileBindings.get(tileId)
        if (prev === countryId) return

        const shields = this.shields.get(tileId) ?? 0
        if (prev !== undefined && shields > 0) {
            this.shield(tileId, prev, shields - 1, clicked)
            return
        }

        this.tileBindings.set(tileId, countryId)
        this.holders.set(tileId, {accountId: by, countryCode: countryId, takenAt: Date.now()})
        this.shields.delete(tileId)
        this.tally?.moved(tileId, prev, countryId)
        this.trip(tileId, countryId, by)
        const version = this.write()
        this.updateListeners.forEach(l => l({
            tile: tileId,
            previousCountry: prev,
            newCountry: countryId,
            clicked,
            shields: 0,
            version,
            ...(clicked && named && by !== "" && {by}),
        }))
        this.fortifyIfWhole(tileId, countryId)
    }

    private fortifyIfWhole(tile: number, countryId: string) {
        const fortified = this.fortresses?.fortify(tile, countryId)
        if (!fortified) return

        for (const member of fortified.tiles) {
            this.shields.set(member, Math.min((this.shields.get(member) ?? 0) + 1, TILE_SHIELDS))
        }
        this.fortifications.set(fortified.province, {accountId: this.holders.get(tile)?.accountId ?? "", countryCode: countryId, at: Date.now()})
        const version = this.write()
        this.flushUpdates()
        this.fortificationCallbacks.forEach((callback) => callback({province: fortified.province, countryId, tile, version}))
    }

    public provinceTiles(province: number): number {
        return this.fortresses?.tilesOf(province).length ?? 0
    }

    // Takes a landmass for a flag, shields and all, leaving `leave` tiles to take by hand.
    public takeLandmass(landmass: number, countryId: string, leave = 0) {
        if (!this.landmasses) throw new Error("the landmasses are not loaded yet")
        const tiles = [...this.landmasses.tilesOf(landmass)]
        for (const tile of tiles.slice(0, Math.max(0, tiles.length - leave))) {
            for (let tries = 0; tries <= TILE_SHIELDS && this.tileBindings.get(tile) !== countryId; tries++) {
                this.applyClick(tile, countryId, false)
            }
        }
        return tiles.slice(tiles.length - leave)
    }

    private shield(tile: number, owner: string, shields: number, clicked: boolean) {
        if (shields > 0) this.shields.set(tile, shields)
        else this.shields.delete(tile)

        const version = this.write()
        this.updateListeners.forEach(l => l({tile, previousCountry: owner, newCountry: owner, clicked, shields, version}))
    }

    private strike(tile: number): number | undefined {
        const shields = this.shields.get(tile) ?? 0
        if (shields === 0) return undefined

        if (shields > 1) this.shields.set(tile, shields - 1)
        else this.shields.delete(tile)
        return shields - 1
    }

    public async useVirus(tileId: number, countryId: string): Promise<void> {
        this.refuseBanned()
        countryId = this.play(countryId)
        if (this.charges.viruses === 0) throw new BonusLostError()
        const owner = this.tileBindings.get(tileId)
        if (owner === countryId || this.shields.has(tileId)) throw new VirusRefusedError()

        this.hold({...this.charges, viruses: this.charges.viruses - 1})
        const virus = UUIDv4()
        this.viruses.set(virus, {flag: countryId, victim: owner ?? "", infected: [], infections: 0})
        this.infect(virus, [tileId], FAKE_YOU)
        const stop = this.schedule(VIRUS_EVERY_MS, () => {
            if (!this.viruses.has(virus)) {
                stop()
                return
            }
            void this.spreadVirus(virus)
        })
    }

    private async spreadVirus(id: string) {
        const virus = this.viruses.get(id)
        if (!virus || !this.tilePositions) return
        const generation = this.generation
        const positions = await this.loadPositions()
        if (generation !== this.generation) return
        virus.infected = virus.infected.filter((tile) => this.tileBindings.get(tile) === virus.flag)
        const targets: number[] = []
        for (const from of virus.infected) {
            if (virus.infections + targets.length >= VIRUS_INFECTIONS) break
            const others = tilesWithin(positions, from, this.lengths.spreadRing * 1.3)
                .filter((tile) => this.tileBindings.get(tile) !== virus.flag && !targets.includes(tile))
            if (others.length > 0) targets.push(others[Math.floor(Math.random() * others.length)])
        }
        this.infect(id, targets)
    }

    // Each target is taken, or loses a shield; the virus ends when it infected nothing or made its most infections.
    private infect(id: string, targets: readonly number[], usedBy?: string) {
        const virus = this.viruses.get(id)
        if (!virus) return
        const taken: number[] = []
        const struck: {tile: number, shields: number}[] = []
        for (const tile of targets) {
            virus.infections++
            const left = this.strike(tile)
            if (left !== undefined) {
                struck.push({tile, shields: left})
                continue
            }
            const owner = this.tileBindings.get(tile)
            this.tileBindings.set(tile, virus.flag)
            this.holders.set(tile, {accountId: FAKE_YOU, countryCode: virus.flag, takenAt: Date.now()})
            this.tally?.moved(tile, owner, virus.flag)
            this.trip(tile, virus.flag)
            taken.push(tile)
        }
        virus.infected.push(...taken)
        const ended = targets.length === 0 || virus.infected.length === 0 || virus.infections >= VIRUS_INFECTIONS
        if (ended) this.viruses.delete(id)

        const spread: VirusSpread = {
            virus: id, countryId: virus.flag, victimCountryId: virus.victim, taken, struck, ended, version: this.write(),
            ...(usedBy !== undefined && {by: usedBy}),
        }
        this.flushUpdates()
        this.bonusCallbacks.forEach(handlers => handlers.onVirusSpread(spread))
    }

    public async placeShield(tileId: number, countryId: string): Promise<void> {
        this.refuseBanned()
        countryId = this.play(countryId)
        if (this.charges.shields === 0) throw new BonusLostError()
        if (!this.botShield(tileId, countryId)) throw new ShieldRefusedError()

        this.hold({...this.charges, shields: this.charges.shields - 1})
    }

    public botShield(tile: number, countryId: string): boolean {
        const shields = this.shields.get(tile) ?? 0
        if (this.tileBindings.get(tile) !== countryId || shields >= TILE_SHIELDS) return false

        this.shield(tile, countryId, shields + 1, false)
        return true
    }

    private allow(countryId: string, cost: number): boolean {
        this.refill()

        this.pace = 1 / this.price(countryId).slowdown
        this.spent = cost
        if (this.tokens < cost) return false
        this.tokens -= cost
        return true
    }

    private refill() {
        const now = Date.now()
        this.tokens = Math.min(
            CLICK_BURST,
            this.tokens + ((now - this.lastRefillMs) / 1000) * this.perSecond(),
        )
        this.lastRefillMs = now
    }

    public listenForBonuses(handlers: BonusHandlers): () => void {
        const identifier = UUIDv4()
        this.bonusCallbacks.set(identifier, handlers)
        handlers.onRules(this.rules)
        handlers.onCharges(this.charges)
        handlers.onMines(this.minefield())
        handlers.onTraps(this.trapline())
        handlers.onRallies(this.rallies.on(budgetNow()))

        return () => this.bonusCallbacks.delete(identifier)
    }

    public listenForBoxes(onOffered: (offer: BoxOffer) => void): () => void {
        const identifier = UUIDv4()
        this.boxCallbacks.set(identifier, onOffered)

        return () => this.boxCallbacks.delete(identifier)
    }

    // As the bonuses module draws what a box held a moment after its catch, and planet's stream says what it added.
    public async claimBox(token: string): Promise<BonusReward | undefined> {
        const offer = this.offered

        if (!offer || offer.token !== token || budgetNow() > offer.expiresAt) {
            throw new BonusLostError()
        }

        this.offered = undefined
        return new Promise(resolve => {
            this.schedule(FAKE_REWARD_DELAY_MS, () => {
                const kinds = this.offerable()
                resolve(this.grant(kinds[Math.floor(Math.random() * kinds.length)]).reward)
            }, "once", () => resolve(undefined))
        })
    }

    public listenForQuizzes(onOffered: (offer: QuizOffer) => void): () => void {
        const identifier = UUIDv4()
        this.quizCallbacks.set(identifier, onOffered)

        return () => this.quizCallbacks.delete(identifier)
    }

    public async openQuiz(token: string): Promise<QuizQuestion> {
        const quiz = this.quiz
        if (!quiz || quiz.token !== token || budgetNow() > quiz.expiresAt) throw new BonusLostError()

        quiz.deadline ??= budgetNow() + QUIZ_ANSWER_MS

        return {
            text: quiz.asked.text,
            choices: [...quiz.asked.choices],
            deadline: quiz.deadline,
            window: QUIZ_ANSWER_MS,
        }
    }

    public async answerQuiz(token: string, choice: number): Promise<QuizOutcome> {
        const quiz = this.quiz
        if (!quiz || quiz.token !== token || quiz.deadline === undefined) throw new BonusLostError()

        this.quiz = undefined

        const correct = budgetNow() <= quiz.deadline && choice === quiz.asked.correct
        if (correct) this.schedule(FAKE_REWARD_DELAY_MS, () => this.payRightAnswer(), "once")

        return {correct, correctChoice: quiz.asked.correct}
    }

    public listenForRewards(onRewarded: (reward: BonusReward) => void): () => void {
        const identifier = UUIDv4()
        this.rewardCallbacks.set(identifier, onRewarded)

        return () => this.rewardCallbacks.delete(identifier)
    }

    // As the bonuses module pays a right answer a moment after it was told, and planet's stream says what it added.
    private payRightAnswer() {
        const kinds = this.offerable()
        const {reward} = this.grant(kinds[Math.floor(Math.random() * kinds.length)])
        this.rewardCallbacks.forEach(callback => callback(reward))
    }

    public offerBox(): BoxOffer {
        const offer: BoxOffer = {
            token: UUIDv4(),
            seed: Math.floor(Math.random() * 0xffffffff),
            expiresAt: budgetNow() + BONUS_OFFER_TTL_MS,
        }

        this.offered = offer
        this.boxCallbacks.forEach(callback => callback(offer))
        return offer
    }

    private offerable() {
        return BONUS_KINDS.filter((kind) => (kind !== "bomb" || !!this.tilePositions) && (kind !== "spreadClicks" || !this.rules.spreadOff) &&
            (kind !== "rally" || !this.rules.ralliesOff))
    }

    public offerQuiz(): QuizOffer {
        const asked = FAKE_QUIZZES[Math.floor(Math.random() * FAKE_QUIZZES.length)]
        this.quiz = {token: UUIDv4(), expiresAt: budgetNow() + QUIZ_OFFER_TTL_MS, asked}

        const offer: QuizOffer = {token: this.quiz.token, expiresAt: this.quiz.expiresAt}
        this.quizCallbacks.forEach(callback => callback(offer))

        return offer
    }

    public grantBomb(): ClaimedBonus {
        return this.grant("bomb")
    }

    public listenForBombs(onDropped: (drop: BombDrop) => void): () => void {
        const identifier = UUIDv4()
        this.bombCallbacks.set(identifier, onDropped)
        return () => this.bombCallbacks.delete(identifier)
    }

    public async dropBomb(target: GlobePoint, countryId: string): Promise<void> {
        this.refuseBanned()
        countryId = this.play(countryId)
        if (this.charges.bombs === 0) throw new BonusLostError()

        this.hold({...this.charges, bombs: this.charges.bombs - 1})
        if (!this.tilePositions) return
        const positions = await this.positionsWhenAwake()
        if (!this.closed) this.explode(positions, target, countryId, FAKE_YOU)
    }

    public async botBomb(tile: number, countryId: string) {
        if (!this.tilePositions || this.sleeping || this.closed) return
        const generation = this.generation
        const positions = await this.loadPositions()
        if (generation !== this.generation) return
        const o = (tile - 1) * 3
        const by = FAKE_TAKERS[tile % FAKE_TAKERS.length]
        this.explode(positions, {x: positions[o], y: positions[o + 1], z: positions[o + 2]}, countryId, by === "" ? undefined : by)
    }

    // A crowd of named players around a tile, each taking a tile near it in turn, for the tags on the map. It stops
    // when called again with no player.
    public async crowd(accounts: readonly string[], around: number): Promise<void> {
        const version = ++this.crowdVersion
        this.stopCrowd?.()
        this.stopCrowd = undefined
        if (accounts.length === 0 || !this.tilePositions) return
        const positions = await this.loadPositions()
        if (version !== this.crowdVersion || this.closed) return
        const codes = [...Countries.keys()]
        let near: number[] | undefined
        let turn = 0
        this.stopCrowd = this.schedule(CROWD_CLICK_EVERY_MS, () => {
            near ??= tilesWithin(positions, around, this.lengths.spreadRing * 14)
            const index = turn++ % accounts.length
            // Each player keeps to its own part of the place, and takes it for a flag and then for another.
            const part = Math.floor(near.length / accounts.length) || 1
            const tile = near[(index * part + Math.floor(Math.random() * part)) % near.length]
            const flag = codes[(index + Math.floor(turn / accounts.length)) % codes.length]
            this.shields.delete(tile)
            this.applyClick(tile, flag, true, accounts[index])
        })
    }

    // The tile the page clicked last, or a tile in France before any click.
    public lastClicked = 1

    private explode(positions: Float32Array, target: GlobePoint, countryId: string, by?: string) {
        const {tile, arc, point} = nearestTile(positions, target)
        const onLand = tile !== undefined && arc <= this.lengths.seaReach
        const waves = !onLand && arc < this.lengths.waveReach
            ? fakeWave(positions, point, this.lengths, (id) => this.tileBindings.has(id) ? this.shields.get(id) ?? 0 : 0)
            : []
        const hits = onLand
            ? tilesWithin(positions, tile, this.lengths.bombRadius).map((id) => ({tile: id, afterMs: 0, struck: 1}))
            : waves

        const cleared: number[] = []
        const struck: {tile: number, shields: number}[] = []
        for (const hit of hits) {
            const id = hit.tile
            this.mines.delete(id)
            this.traps.delete(id)
            const owner = this.tileBindings.get(id)
            if (owner === undefined) continue
            let left: number | undefined
            for (let strikes = 0; strikes < hit.struck; strikes++) left = this.strike(id) ?? left
            if (left !== undefined) {
                struck.push({tile: id, shields: left})
                continue
            }
            this.tally?.moved(id, owner, undefined)
            this.tileBindings.delete(id)
            this.holders.delete(id)
            cleared.push(id)
        }

        const drop: BombDrop = {
            tile: onLand ? tile : undefined,
            point,
            countryId,
            radius: this.lengths.bombRadius,
            cleared,
            struck,
            version: this.write(),
            ...(by !== undefined && {by}),
            ...(waves.length > 0 && {wave: {
                reach: this.lengths.waveReach,
                depth: WAVE_DEPTH,
                tiles: waves.map(({tile: id, afterMs}) => ({tile: id, afterMs})),
            }}),
        }
        this.flushUpdates()
        this.bombCallbacks.forEach((callback) => callback(drop))
    }

    private loadPositions(): Promise<Float32Array> {
        this.positions ??= this.tilePositions!()
        return this.positions
    }

    // A player's accepted action waits for the map. Autonomous actions instead
    // check the generation after loading and skip a tick that crossed a match.
    private async positionsWhenAwake(): Promise<Float32Array> {
        const positions = await this.loadPositions()
        while (this.sleeping) await this.sleeping
        return positions
    }

    public listenForUpdates(
        callback: (update: Update) => void
    ): () => void {
        const identifier = UUIDv4()
        this.updateListeners.set(identifier, callback)
        return () => {
            this.updateListeners.delete(identifier)
        }
    }

    public listenForUpdatesBatch(
        callback: (updates: Update[]) => void,
    ): () => void {
        const id = UUIDv4()
        this.updateBatchCallbacks.set(id, callback)
        return () => {
            this.updateBatchCallbacks.delete(id)
        }
    }

    // The fake's stream opens on its board, as the server's first heartbeat names it.
    public listenForOpenings(callback: (version: MapVersion) => void): () => void {
        const id = UUIDv4()
        this.openingCallbacks.set(id, callback)
        this.flushUpdates()
        if (this.boards?.opened(this.board)) return () => this.openingCallbacks.delete(id)
        callback(this.version())
        return () => this.openingCallbacks.delete(id)
    }

    public listenForHoldings(callback: (change: Counts) => void): () => void {
        const id = UUIDv4()
        this.holdingsCallbacks.set(id, callback)
        return () => this.holdingsCallbacks.delete(id)
    }

    public listenForKnockOuts(): () => void {
        return () => {}
    }

    public listenForCutOffs(): () => void {
        return () => {}
    }

    public listenForFortifications(callback: (fortification: Fortification) => void): () => void {
        const id = UUIDv4()
        this.fortificationCallbacks.set(id, callback)
        return () => this.fortificationCallbacks.delete(id)
    }

    public async landmass(landmass: number): Promise<LandmassState> {
        const held = new Map<string, LandmassHolder>()
        for (const tile of this.landmasses?.tilesOf(landmass) ?? []) {
            const holder = this.holders.get(tile)
            if (!holder?.accountId || this.tileBindings.get(tile) !== holder.countryCode) continue
            const key = `${holder.accountId} ${holder.countryCode}`
            const holding = held.get(key) ?? {accountId: holder.accountId, countryCode: holder.countryCode, tiles: 0}
            holding.tiles++
            held.set(key, holding)
        }
        const holders = [...held.values()].sort((a, b) => b.tiles - a.tiles || a.accountId.localeCompare(b.accountId))
        return {holders}
    }

    public async province(province: number): Promise<ProvinceState> {
        return {lastFortification: this.fortifications.get(province)}
    }

    public async tileHolder(tile: number): Promise<TileHolder | undefined> {
        return this.holders.get(tile)
    }

    public async getFortresses(): Promise<Map<number, string>> {
        return this.fortresses?.fortresses() ?? new Map()
    }

    public async getHoldings(signal?: AbortSignal): Promise<Counts> {
        await this.ready
        signal?.throwIfAborted()
        if (!this.tally) throw new DOMException("Map closed", "AbortError")
        return this.tally.read(this.version())
    }

    // The board the fake plays, as GetMap names it.
    public async readBoard(): Promise<string> {
        return this.board
    }

    public async getOwnerships(
        ranges: readonly TileRange[],
        callback: (ownerships: Ownerships) => void,
        signal?: AbortSignal,
    ) {
        await this.ready
        let yieldAt = performance.now() + MAP_READ_SLICE_MS
        for (const range of ranges) {
            // Unlike network responses, the fake can deliver a whole planet in
            // one task. Give input and drawing a turn between expensive batches.
            if (performance.now() >= yieldAt) {
                await new Promise<void>(resolve => setTimeout(resolve, 0))
                yieldAt = performance.now() + MAP_READ_SLICE_MS
            }
            while (this.sleeping && !signal?.aborted) await this.sleeping
            signal?.throwIfAborted()
            if (this.closed) return
            if ((this.boards?.answered(this.board) ?? "drawn") !== "drawn") continue

            const bindings = new Map<number, string>()
            const shields = new Map<number, number>()
            for (let tile = range.start; tile <= range.end; tile++) {
                const owner = this.tileBindings.get(tile)
                if (owner) bindings.set(tile, owner)
                const held = this.shields.get(tile)
                if (held) shields.set(tile, held)
            }
            const infected = new Map<number, string>()
            for (const [virus, {flag, infected: tiles}] of this.viruses) {
                for (const tile of tiles) {
                    if (tile >= range.start && tile <= range.end && this.tileBindings.get(tile) === flag) infected.set(tile, virus)
                }
            }
            callback({range, version: this.version(), bindings, shields, knockedOut: [], infected, seats: new Map()})
        }
    }
}

function drawUpTo(most: number): number {
    return drawBetween(1, most)
}

function drawBetween(least: number, most: number): number {
    return least + Math.floor(Math.random() * (most - least + 1))
}

function rewardOfKind({bombRadius}: Lengths, kind: BonusReward["kind"], amount = 1): BonusReward {
    switch (kind) {
        case "bomb":
            return {kind, radius: bombRadius, bombs: amount}
        case "encloseClicks":
            return {kind, shapes: amount, maxTiles: ENCLOSE_MAX_TILES}
        case "spreadClicks":
            return {kind, clicks: amount}
        case "refill":
            return {kind, refills: amount}
        case "shields":
            return {kind, shields: amount}
        case "virus":
            return {kind, viruses: amount}
        case "mine":
            return {kind, mines: amount}
        case "rally":
            return {kind, rallies: amount}
        case "trap":
            return {kind, traps: amount}
    }
}

// The fake has no lattice: along each bearing from the point, the nearest tile is the coast, and the tiles behind it flood.
function fakeWave(
    positions: Float32Array, point: GlobePoint, {spreadRing: spacing, waveReach: reach}: Lengths, shieldsOn: (tile: number) => number,
): {tile: number, afterMs: number, struck: number}[] {
    const bearings = 72
    const {x, y, z} = point
    const across = Math.hypot(z, x) || 1
    const east = [-z / across, 0, x / across]
    const north = [y * east[2], z * east[0] - x * east[2], -y * east[0]]
    const coast = new Array<number>(bearings).fill(Infinity)
    const near: {tile: number, arc: number, bearing: number}[] = []
    for (let i = 0; i < positions.length / 3; i++) {
        const px = positions[i * 3], py = positions[i * 3 + 1], pz = positions[i * 3 + 2]
        const length = Math.hypot(px, py, pz) || 1
        const arc = Math.acos(Math.min((px * x + py * y + pz * z) / length, 1))
        if (arc >= reach) continue
        const toEast = px * east[0] + pz * east[2], toNorth = px * north[0] + py * north[1] + pz * north[2]
        const bearing = Math.floor((Math.atan2(toNorth, toEast) / (2 * Math.PI) + 0.5) * bearings) % bearings
        coast[bearing] = Math.min(coast[bearing], arc)
        near.push({tile: i + 1, arc, bearing})
    }

    const hits = near.flatMap(({tile, arc, bearing}) => {
        const shore = coast[bearing]
        const power = Math.ceil(WAVE_DEPTH * (1 - shore / reach))
        const inland = Math.round((arc - shore) / spacing)
        if (inland >= power) return []
        const afterMs = (shore / spacing / WAVE_SPEED + inland * 0.22) * 1000
        return [{tile, afterMs, struck: Math.min(shieldsOn(tile), power - inland)}]
    }).sort((a, b) => a.afterMs - b.afterMs)

    let work = 0
    return hits.filter((hit) => {
        if (work >= WAVE_CAP) return false
        work += Math.max(hit.struck, 1)
        return true
    })
}
