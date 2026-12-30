import {Outbreak, SeedBlock, Tissue} from "../gen/grpc/void/v1/void_pb.ts"
import type {GamemasterService} from "../gen/grpc/gamemaster/v1/gamemaster_connect.ts"
import {
    AllegianceLockedError,
    AllegianceSource,
    ArenaFinishSource,
    BankFullError,
    BannedError,
    BombDrop,
    Bomber,
    BonusHandlers,
    BonusListener,
    BombRefusedError,
    BonusLostError,
    ChargesRefresher,
    GrantRulesRefresher,
    Counts,
    Enclosure,
    Fortification,
    KnockOut,
    CutOff,
    GlobePoint,
    Ownerships,
    OwnershipsGetter,
    RateLimitedError,
    Refiller,
    Shielder,
    ShieldRefusedError,
    SpreadClick,
    TileClicker,
    LandmassReader,
    LandmassState,
    MapVersion,
    ProvinceReader,
    ProvinceState,
    TileHolder,
    TileHolders,
    TileRange,
    Update,
    UpdatesListener,
    VoidAdvance,
    VoidPatch,
    VoidSeedBlock,
    VoidTarget,
    VPNBlockedError,
    FrozenError,
    GrantSource,
    Infector,
    OccupationChangedError,
    OutOfReachError,
    SessionSource,
    VirusRefusedError,
    VirusSpread,
    Miner,
    MineRefusedError,
    Rallier,
    RallyRefusedError,
    MineLaid,
    Minefield,
    MinesExploded,
    TrapLaid,
    Trapline,
    TrapRefusedError,
    Trapper,
    TrapSprung,
    MoveStatus,
    MoveOfferSource,
} from "./backend.ts";
import {ALL_OFF, BonusReward, BonusRules, Charges, NO_CHARGES, Switches} from "../domain/bonus.ts";
import {Allegiance} from "../domain/allegiance.ts";
import {eventFlags, VOID_FLAG} from "../domain/countries.ts";
import {
    Allegiance as AllegianceMessage,
    AdvanceFeedback,
    AdvanceFeedback_Result,
    BanRefusal,
    BombRefusal,
    FrozenRefusal,
    ChargesHeld,
    ClickBudget as ClickBudgetMessage,
    GetHoldingsResponse,
    GetMapResponse,
    HoldingsChanged,
    LandmassHoldings,
    ProvinceHoldings,
    MapVersion as MapVersionMessage,
    PlanetEvent,
    type Occupation,
    ReachRefusal,
    SharedWith,
    VirusRefusal,
    MineRefusal,
    TrapRefusal,
    RallyRefusal,
    Rally as RallyMessage,
    MoveState,
    MoveStatus as MoveStatusMessage,
} from "../gen/grpc/planet/v1/planet_pb.ts";
import {ClickBudget, ClickBudgetSource, ClickPrice, now as budgetNow, SharedBy, withInFlight} from "./clickBudget.ts";
import {Rallies, Rally, WHOLE_CLICK} from "../domain/rallies.ts";
import {ClickService} from "../gen/grpc/planet/v1/planet_connect.ts";
import {BonusService} from "../gen/grpc/bonuses/v1/bonuses_connect.ts";
import {chargeKindOf, rewardOf, storageByKind} from "./bonusKind.ts";
import {Code, ConnectError, createPromiseClient, PromiseClient} from "@connectrpc/connect";
import {clientTransport} from "./clientTransport.ts";
import {v4 as generateUUID} from 'uuid';
import {Config, NO_TIMEOUT, openStream, retrying, retryingAtOnce} from "@clickplanet/net/transport.ts";
import {NoSession, SESSION_HEADER, SessionProvider, SessionUnavailableError, withClickSession} from "./session.ts";
import type {BoardChanges} from "./boards.ts";

export type {Config}

export function newClickServiceClient(config: Config): PromiseClient<typeof ClickService> {
    return createPromiseClient(ClickService, clientTransport(config))
}

type GrantRules = Pick<BonusRules, "signInRefill" | "gatesOn" | "openKinds">

const NO_GRANT: GrantRules = {signInRefill: false, gatesOn: false, openKinds: []}

function sameGrant(a: GrantRules, b: GrantRules): boolean {
    return a.signInRefill === b.signInRefill && a.gatesOn === b.gatesOn && a.openKinds.join() === b.openKinds.join()
}

export class PlanetBackend implements TileClicker, OwnershipsGetter, UpdatesListener, ClickBudgetSource, BonusListener, GrantSource, SessionSource, Bomber, Refiller, Shielder, Infector, Miner, Trapper, Rallier, AllegianceSource, MoveOfferSource, ArenaFinishSource, ChargesRefresher, GrantRulesRefresher, TileHolders, LandmassReader, ProvinceReader {
    private pendingUpdates: Update[] = []
    private readonly voidListeners = new Set<(change: VoidPatch) => void>()
    private readonly updateBatchCallbacks = new Map<string, (updates: Update[]) => void>()
    private readonly updateCallbacks = new Map<string, (update: Update) => void>()
    private readonly bonusCallbacks = new Map<string, BonusHandlers>()
    private readonly grantCallbacks = new Map<string, (rewards: BonusReward[]) => void>()
    private readonly sessionCallbacks = new Map<string, (token: string) => void>()
    private readonly bombCallbacks = new Map<string, (drop: BombDrop) => void>()
    private readonly budgetCallbacks = new Map<string, (budget: ClickBudget) => void>()
    private readonly openingCallbacks = new Map<string, (version: MapVersion) => void>()
    private readonly holdingsCallbacks = new Map<string, (change: Counts) => void>()
    private readonly fortificationCallbacks = new Map<string, (fortification: Fortification) => void>()
    private readonly knockOutCallbacks = new Map<string, (knockOut: KnockOut) => void>()
    private readonly cutOffCallbacks = new Map<string, (cutOff: CutOff) => void>()
    private readonly allegianceCallbacks = new Map<string, (allegiance: Allegiance | undefined) => void>()
    private readonly moveStatusCallbacks = new Map<string, (status: MoveStatus | undefined) => void>()
    private readonly finishCallbacks = new Map<string, (arenaId: string) => void>()
    private flushTimer?: ReturnType<typeof setInterval>
    private stopListening?: () => void
    private world = new AbortController()
    private closed = false

    private streamToken: string | undefined

    // The version of the last thing the stream told its listeners, and whether the next message opens a connection.
    private streamVersion: MapVersion | undefined
    private opening = false

    private budgetAnchor: ClickBudget | undefined
    // The same account bank is reported in different units after a side switch.
    private sideRevision = 0

    // What the clicks in flight take from the bank, as the page counts them.
    private inFlight = 0

    // Every rally on, of every flag: what says until when a click's discount lasts.
    private readonly rallies = new Rallies()

    private budgetCountry = ""

    private rules: BonusRules | undefined
    // A delayed read from before a battle must not replace the new storage limits.
    private rulesAsked = 0

    // The bonuses module's rules, read apart from planet's and told inside BonusRules.
    private grant: GrantRules = NO_GRANT

    private charges: Charges = NO_CHARGES
    // A newer inventory read or a grant on the stream supersedes a read already in flight.
    private chargesAsked = 0

    private allegiance: Allegiance | undefined

    // Each read of the flag is numbered as it goes out: one that answers after a newer one is dropped.
    private allegianceAsked = 0
    private allegianceHeld = 0

    private flagged: {token: string, ready: Promise<void>} | undefined

    private moveStatus: MoveStatus | undefined
    private moveIdentity: string | undefined

    // The epoch of the map whose arena finished: it takes no play until the close starts another, whatever GetBudget says.
    private finishedEpoch: number | undefined

    // Each read of the offer is numbered as it goes out: one that answers after a newer one, or after the stream, is dropped.
    private moveOfferAsked = 0

    private readonly stopFollowingTokens: () => void

    // With no bonuses client, as in a test of the map alone, a sign-in earns no refill the page says. With no board
    // changes, every answer is drawn whatever board it names.
    constructor(
        private client: PromiseClient<typeof ClickService>,
        private batchUpdateDurationMs: number,
        private session: SessionProvider = new NoSession(),
        private bonuses?: PromiseClient<typeof BonusService>,
        private boards?: BoardChanges,
        private moves?: Pick<PromiseClient<typeof GamemasterService>, "getMoveOffer" | "moveTiles">,
    ) {
        this.startWorld()
        // A new token, including one recovered after a network change, reopens the stream and reloads the flag.
        this.stopFollowingTokens = session.listenForTokens?.((token) => this.followSession(token)) ?? (() => {})

        this.listenForUpdates((update) => {
            this.pendingUpdates.push(update)
        })
    }

    // A newly started stream won't report onResumed. Repeat the initial reads
    // and let the next opening heartbeat reconcile the globe's map versions.
    private startWorld() {
        void this.readBudget()
        void this.readRules()
        void this.refreshGrantRules()
        this.stopListening = this.openEventStream()
        void this.followIdentity()
        this.flushTimer = setInterval(() => this.flushUpdates(), this.batchUpdateDurationMs)
    }

    public sleepWorld(asleep: boolean) {
        if (this.closed || this.world.signal.aborted === asleep) return
        if (asleep) {
            this.world.abort()
            this.stopListening?.()
            clearInterval(this.flushTimer)
            this.flushUpdates()
        } else {
            this.world = new AbortController()
            this.startWorld()
        }
    }

    private flushUpdates() {
        if (this.pendingUpdates.length === 0) return
        const updates = this.pendingUpdates
        this.pendingUpdates = []
        this.updateBatchCallbacks.forEach(callback => callback(updates))
    }

    public close() {
        this.closed = true
        this.world.abort()
        clearInterval(this.flushTimer)
        this.stopListening?.()
        this.stopFollowingTokens()
        this.voidListeners.clear()
        this.updateBatchCallbacks.clear()
        this.updateCallbacks.clear()
        this.bonusCallbacks.clear()
        this.grantCallbacks.clear()
        this.sessionCallbacks.clear()
        this.bombCallbacks.clear()
        this.budgetCallbacks.clear()
        this.openingCallbacks.clear()
        this.holdingsCallbacks.clear()
        this.fortificationCallbacks.clear()
        this.knockOutCallbacks.clear()
        this.cutOffCallbacks.clear()
        this.allegianceCallbacks.clear()
        this.moveStatusCallbacks.clear()
        this.finishCallbacks.clear()
        this.pendingUpdates = []
    }

    public async strikeWorldVoid(tileId: number, countryId: string, target: VoidTarget, switches: Switches = ALL_OFF, cost = WHOLE_CLICK) {
        await this.spendClick(tileId, countryId, switches, cost, target)
    }

    public supportingVoid(): MapVersion | undefined {
        const side = this.allegiance?.occupation
        return side?.supporting ? side.opening : undefined
    }

    public advanceWorldVoid(tileId: number, countryId: string, opening: MapVersion) {
        return this.spendClick(tileId, countryId, ALL_OFF, WHOLE_CLICK, {advance: opening})
    }

    public async clickTile(tileId: number, countryId: string, switches: Switches = ALL_OFF, cost = WHOLE_CLICK) {
        await this.spendClick(tileId, countryId, switches, cost)
    }

    private async spendClick(tileId: number, countryId: string, switches: Switches, cost: number, target?: VoidTarget | {advance: MapVersion}) {
        this.inFlight += cost
        this.reportBudget()

        try {
            return await withClickSession(this.session, (headers, token) =>
                this.click(headers, token, tileId, countryId, switches, target))
        } catch (e) {
            if (target && e instanceof ConnectError && e.code === Code.Aborted) {
                const advance = "advance" in target ? advanceOf(e.findDetails(AdvanceFeedback)[0]) : undefined
                throw new OccupationChangedError({cause: e, advance})
            }
            throw asClickError(e)
        } finally {
            this.inFlight -= cost
            this.reportBudget()
        }
    }

    private async click(
        headers: Headers, token: string | undefined, tileId: number, countryId: string, {spread, enclose}: Switches, target?: VoidTarget | {advance: MapVersion},
    ): Promise<VoidAdvance | undefined> {
        await this.ensureFlag(token, countryId)

        const side = this.sideRevision
        try {
            // A lost success response must not spend a second hit on the same living cell.
            const res = target
                ? await this.client.click({
                    tileId, countryId, spread, enclose, ...("advance" in target
                        ? {advanceOccupation: openingOf(target.advance)}
                        : {occupationTarget: targetOf(target)}),
                }, {headers})
                : await retryingAtOnce(
                    () => this.client.click({tileId, countryId, spread, enclose}, {headers}),
                    `click ${tileId}`,
                )
            if (side === this.sideRevision) this.anchorBudget(res.budget, countryId)
            this.followSession(token)
            if (spread && !this.rules?.spreadUnlimited && !this.rules?.spreadOff && this.charges.spreadClicksLeft > 0) {
                this.holdCharges({...this.charges, spreadClicksLeft: this.charges.spreadClicksLeft - 1})
            }
            if (target && "advance" in target) return advanceOf(res.advance)
        } catch (e) {
            if (side === this.sideRevision) this.anchorBudget(budgetDetailOf(e), countryId)
            this.holdRefusal(e)
            throw e
        }
    }

    private async readBudget(): Promise<void> {
        const {signal} = this.world
        if (signal.aborted) return
        const countryId = this.budgetCountry
        const side = this.sideRevision

        const headers = new Headers()
        const token = await this.session.identity()
        if (signal.aborted) return
        if (token) headers.set(SESSION_HEADER, token)

        try {
            const res = await this.client.getBudget({countryId}, {headers, signal})
            if (!signal.aborted && side === this.sideRevision) this.anchorBudget(res.budget, countryId)
        } catch (e) {
            if (signal.aborted) return
            if (e instanceof ConnectError && e.code === Code.Unimplemented) return
            console.error("could not read the click budget", e)
        }
    }

    private anchorBudget(budget: ClickBudgetMessage | undefined, countryId: string): void {
        if (!budget || budget.capacity === 0) return
        const priced = this.budgetCountry === "" || countryId === this.budgetCountry

        this.budgetAnchor = {
            tokens: budget.tokens,
            capacity: budget.capacity,
            perSecond: budget.refillPerSecond,
            price: priced ? priceOf(budget) : this.budgetAnchor?.price,
            linkedMultiplier: budget.linkedMultiplier > 1 ? budget.linkedMultiplier : undefined,
            rally: this.discountOf(budget.spent, countryId),
            sharedWith: SHARED_BY[budget.sharedWith],
            frozen: budget.frozen,
            fastStart: budget.fastStart,
            readAt: budgetNow(),
        }

        this.reportBudget()
    }

    // A click that took less than a whole one was inside a ring of its flag: the bank says so while a ring of it is on.
    private discountOf(spent: number, countryId: string): ClickBudget["rally"] {
        if (spent <= 0 || spent >= WHOLE_CLICK) return undefined
        const ends = this.rallies.on(budgetNow()).filter((rally) => rally.countryId === countryId).map((rally) => rally.endsAt)
        return ends.length > 0 ? {cost: spent, until: Math.max(...ends)} : undefined
    }

    public priceFor(countryId: string): void {
        if (countryId === this.budgetCountry) return

        this.budgetCountry = countryId
        void this.readBudget()
    }

    private reportBudget(): void {
        const budget = this.reportedBudget()
        if (budget) this.budgetCallbacks.forEach(callback => callback(budget))
    }

    private reportedBudget(): ClickBudget | undefined {
        const anchor = this.budgetAnchor
        if (!anchor) return undefined
        return {...withInFlight(anchor, this.inFlight), frozen: anchor.frozen || this.arenaFinished()}
    }

    private arenaFinished(): boolean {
        return this.finishedEpoch !== undefined && this.finishedEpoch === this.streamVersion?.epoch
    }

    public watchClickBudget(callback: (budget: ClickBudget) => void): () => void {
        const id = generateUUID()
        this.budgetCallbacks.set(id, callback)

        const budget = this.reportedBudget()
        if (budget) callback(budget)

        return () => this.budgetCallbacks.delete(id)
    }

    // The board the map plays, as GetMap names it: one tile, the first, which every board has.
    public async readBoard(signal?: AbortSignal): Promise<string> {
        const res = await retrying(() => this.client.getMap({startTileId: 1, endTileId: 1}, {signal}), "getMap's board", signal)
        return res.board
    }

    // A batch on another board than the one drawn is not handed over: the page reads it again once the browser's copy is
    // past, or reloads (boards.ts).
    public async getOwnerships(
        ranges: readonly TileRange[],
        callback: (ownerships: Ownerships) => void,
        signal?: AbortSignal,
    ) {
        const reading = new AbortController()
        const stop = () => reading.abort(signal?.reason)
        if (signal?.aborted) stop()
        signal?.addEventListener("abort", stop, {once: true})

        // Each worker claims its next range synchronously before awaiting the network.
        let next = 0
        const read = async () => {
            while (next < ranges.length) {
                const range = ranges[next++]
                const {start, end} = range
                const res = await retrying(
                    () => this.client.getMap({startTileId: start, endTileId: end, acceptDenseShields: true}, {signal: reading.signal}),
                    `getMap ${start}..${end}`,
                    reading.signal,
                )
                reading.signal.throwIfAborted()
                if ((this.boards?.answered(res.board) ?? "drawn") === "drawn") callback(ownershipsOf(res, range))
            }
        }

        const workers = Math.min(ranges.length, MAP_READS_IN_FLIGHT)
        await Promise.all(Array.from({length: workers}, () => read().catch((e) => reading.abort(e))))
        signal?.removeEventListener("abort", stop)
        reading.signal.throwIfAborted()
    }

    public async getHoldings(signal?: AbortSignal): Promise<Counts> {
        return countsOf(await retrying(() => this.client.getHoldings({}, {signal}), "getHoldings", signal))
    }

    public async getFortresses(signal?: AbortSignal): Promise<Map<number, string>> {
        try {
            const res = await retrying(() => this.client.getFortresses({}, {signal}), "getFortresses", signal)
            return new Map(res.fortresses.map(({provinceId, countryId}) => [provinceId, countryId]))
        } catch (e) {
            // A server from before fortifying has no locks to tell.
            if (e instanceof ConnectError && e.code === Code.Unimplemented) return new Map()
            throw e
        }
    }

    public async tileHolder(tile: number, signal?: AbortSignal): Promise<TileHolder | undefined> {
        const {holder} = await this.client.getTileHolder({tileId: tile}, {signal})
        if (!holder) return undefined
        return {accountId: holder.accountId, countryCode: holder.countryId, takenAt: Number(holder.takenAtUnixMs)}
    }

    public async landmass(landmass: number, signal?: AbortSignal): Promise<LandmassState> {
        const {holders} = await this.client.getLandmass({landmassId: landmass}, {signal})
        return {holders: holders.map(({accountId, countryId, tiles}) => ({accountId, countryCode: countryId, tiles}))}
    }

    public async province(province: number, signal?: AbortSignal): Promise<ProvinceState> {
        const {lastFortification: last} = await this.client.getProvince({provinceId: province}, {signal})
        return {
            lastFortification: last && {accountId: last.accountId, countryCode: last.countryId, at: Number(last.fortifiedAtUnixMs)},
        }
    }

    private openEventStream(): () => void {
        return openStream(
            (signal) => {
                const token = this.session.heldIdentity()
                this.streamToken = token

                const headers = new Headers()
                if (token) headers.set(SESSION_HEADER, token)

                this.opening = true
                return this.client.listenForEvents({}, {signal, headers, timeoutMs: NO_TIMEOUT})
            },
            (event) => {
                const opened = this.opening
                this.opening = false

                const heartbeat = heartbeatOf(event)
                if (heartbeat) {
                    // A stream on another board than the page drew reloads it: nothing it sends is of the tiles drawn.
                    if (opened && !this.boards?.opened(openingBoardOf(event))) this.streamOpened(heartbeat)
                    return
                }

                if (event.event.case === "occupation") {
                    this.flushUpdates()
                    if (event.event.value.kind !== "void") {
                        this.streamVersion = versionOf(event.event.value.version)
                        return
                    }
                    const change = voidPatchOf(event.event.value)
                    this.streamVersion = change.version
                    const side = this.allegiance?.occupation?.opening
                    if (side && (!change.area || side.epoch !== change.opening.epoch || side.seq !== change.opening.seq)) {
                        void this.refreshAllegiance()
                    }
                    this.voidListeners.forEach(callback => callback(change))
                    return
                }

                const update = updateOf(event)
                if (update) {
                    this.streamVersion = update.version
                    this.updateCallbacks.forEach(callback => callback(update))
                    return
                }

                const holdings = holdingsChangeOf(event)
                if (holdings) {
                    this.flushUpdates()
                    this.streamVersion = holdings.version
                    this.holdingsCallbacks.forEach(callback => callback(holdings))
                    return
                }

                const drop = bombOf(event)
                if (drop) {
                    // Earlier tile updates go first, or they repaint over the crater.
                    this.flushUpdates()
                    this.streamVersion = drop.version
                    this.bombCallbacks.forEach(callback => callback(drop))
                    return
                }

                if (rulesChanged(event)) {
                    this.readRulesInForce()
                    return
                }

                const fortification = fortificationOf(event)
                if (fortification) {
                    // Its shields go on the owners the earlier updates leave.
                    this.flushUpdates()
                    this.streamVersion = fortification.version
                    this.fortificationCallbacks.forEach(callback => callback(fortification))
                    return
                }

                const knockOut = knockOutOf(event)
                if (knockOut) {
                    // The take of the capital goes first.
                    this.flushUpdates()
                    this.streamVersion = knockOut.version
                    this.knockOutCallbacks.forEach(callback => callback(knockOut))
                    return
                }

                const cutOff = cutOffOf(event)
                if (cutOff) {
                    // The take that cut the land goes first.
                    this.flushUpdates()
                    this.streamVersion = cutOff.version
                    this.cutOffCallbacks.forEach(callback => callback(cutOff))
                    return
                }

                const enclosure = enclosureOf(event)
                if (enclosure) {
                    // Earlier tile updates go first, or they repaint over the tiles it took.
                    this.flushUpdates()
                    this.streamVersion = enclosure.version
                    if (enclosure.yours && !this.rules?.enclosuresUnlimited && this.charges.enclosures > 0) {
                        this.holdCharges({...this.charges, enclosures: this.charges.enclosures - 1})
                    }
                    this.bonusCallbacks.forEach(handlers => handlers.onEnclosed(enclosure))
                    return
                }

                const virus = virusSpreadOf(event)
                if (virus) {
                    // Earlier tile updates go first, or they repaint over the tiles it took.
                    this.flushUpdates()
                    this.streamVersion = virus.version
                    this.bonusCallbacks.forEach(handlers => handlers.onVirusSpread(virus))
                    return
                }

                const explosion = minesExplodedOf(event)
                if (explosion) {
                    // The take that set the mines off goes first.
                    this.flushUpdates()
                    this.streamVersion = explosion.version
                    this.bonusCallbacks.forEach(handlers => handlers.onMinesExploded(explosion))
                    return
                }

                // A rally changes no tile, so it counts no version either.
                const called = rallyCalledOf(event)
                if (called) {
                    this.keepRally(called)
                    return
                }

                // A mine laid counts no version: the stream's own stays as it is.
                const laid = mineLaidOf(event)
                if (laid) {
                    if (this.allegiance?.policy?.noBonuses) return
                    this.bonusCallbacks.forEach(handlers => handlers.onMineLaid(laid))
                    return
                }

                // A trap laid counts no version either.
                const trapLaid = trapLaidOf(event)
                if (trapLaid) {
                    if (this.allegiance?.policy?.noBonuses) return
                    this.bonusCallbacks.forEach(handlers => handlers.onTrapLaid(trapLaid))
                    return
                }

                // A trap sprung changes no tile: the take that sprang it goes first. A take of the page's account's that
                // came with no answer of its own, a virus's or a mine's, left the bank lower: it is read again.
                const sprung = trapSprungOf(event)
                if (sprung) {
                    this.flushUpdates()
                    if (sprung.yours) void this.readBudget()
                    this.bonusCallbacks.forEach(handlers => handlers.onTrapSprung(sprung))
                    return
                }

                const granted = grantedOf(event)
                if (granted) {
                    this.chargesAsked++
                    this.holdCharges(granted)
                    const rewards = gainedOf(event, this.rules)
                    if (rewards.length > 0) this.grantCallbacks.forEach(callback => callback(rewards))
                    return
                }

                // The account's flag changed on another page, or by a move: this page reads it again and follows it.
                if (event.event.case === "allegianceChanged") {
                    void this.refreshAllegiance()
                    void this.getMoveStatus()
                    return
                }

                if (event.event.case === "moveOfferChanged") {
                    void this.getMoveStatus()
                    void this.refreshAllegiance()
                    return
                }

                const finished = arenaFinishedOf(event)
                if (finished) {
                    this.finishedEpoch = this.streamVersion?.epoch
                    this.reportBudget()
                    this.finishCallbacks.forEach(callback => callback(finished))
                    return
                }

                const spread = spreadOf(event)
                if (spread) this.bonusCallbacks.forEach(handlers => handlers.onSpread(spread))
            },
            "planet events",
            // A gap in the stream may have hidden a rulesChanged or a grant.
            {onResumed: () => {
                this.readRulesInForce()
                void this.refreshCharges()
            }},
        )
    }

    private readRulesInForce(): void {
        void this.readBudget()
        void this.readRules()
        const token = this.streamToken ?? this.session.heldIdentity()
        if (token) void this.readAllegiance(token)
        void this.getMoveStatus()
    }

    // Updates from before a gap land before the globe hears of it, or they would outrank what it reads again.
    private streamOpened(version: MapVersion) {
        this.flushUpdates()
        const finished = this.arenaFinished()
        this.streamVersion = version
        // The close starts another map: the finished one's freeze goes with it.
        if (finished && !this.arenaFinished()) this.reportBudget()
        this.openingCallbacks.forEach(callback => callback(version))
        // A gap may have hidden a mine or a trap laid or a rally called, and a new session may play for another flag.
        void this.readMines()
        void this.readTraps()
        void this.readRallies()
        void this.getMoveStatus()
    }

    public async getMoveStatus(): Promise<MoveStatus | undefined> {
        const {signal} = this.world
        if (signal.aborted) return this.moveStatus
        const token = this.session.heldIdentity()
        const moves = this.moves
        if (!token || !moves) return this.holdMoveStatus(undefined)
        const asked = ++this.moveOfferAsked
        let status: MoveStatus | undefined
        try {
            const headers = new Headers({[SESSION_HEADER]: token})
            const res = await moves.getMoveOffer({}, {headers, signal})
            if (signal.aborted) return this.moveStatus
            status = moveStatusOf(res.status)
        } catch (e) {
            if (signal.aborted) return this.moveStatus
            if (!(e instanceof ConnectError && (e.code === Code.Unimplemented || e.code === Code.Unauthenticated))) {
                console.error("could not read move eligibility", e)
            }
        }
        if (asked !== this.moveOfferAsked || token !== this.session.heldIdentity()) return this.moveStatus
        return this.holdMoveStatus(status)
    }

    private holdMoveStatus(status: MoveStatus | undefined): MoveStatus | undefined {
        this.moveOfferAsked++
        this.moveStatus = status
        this.moveIdentity = status && this.session.heldIdentity()
        this.moveStatusCallbacks.forEach(callback => callback(status))
        return status
    }

    public listenForMoveStatus(callback: (status: MoveStatus | undefined) => void): () => void {
        const id = generateUUID()
        this.moveStatusCallbacks.set(id, callback)
        callback(this.moveStatus)
        return () => this.moveStatusCallbacks.delete(id)
    }

    public async moveTiles(countryId: string, seasonId: string): Promise<void> {
        const token = await this.session.identity()
        if (!token || token !== this.moveIdentity || !this.moves || this.moveStatus?.seasonId !== seasonId) throw new SessionUnavailableError()
        const headers = new Headers({[SESSION_HEADER]: token})
        try {
            await this.moves.moveTiles({countryId, seasonId}, {headers})
        } finally {
            await Promise.all([this.getMoveStatus(), this.refreshAllegiance()])
        }
    }

    public async keepTiles(countryId: string): Promise<void> {
        const token = await this.session.identity()
        if (!token || token !== this.moveIdentity || this.moveStatus?.offer?.countryId !== countryId) return
        try {
            await this.client.keepTiles({countryId}, {headers: new Headers({[SESSION_HEADER]: token})})
        } catch (e) {
            if (!(e instanceof ConnectError && e.code === Code.FailedPrecondition)) throw e
        }
        await this.getMoveStatus()
    }

    // The mines of the flag the server says the caller plays for: no other flag's.
    private async readMines(): Promise<void> {
        if (this.allegiance?.policy?.noBonuses) {
            this.bonusCallbacks.forEach(handlers => handlers.onMines({countryId: "", tiles: [], version: {epoch: 0, seq: 0}}))
            return
        }
        const token = this.streamToken ?? this.session.heldIdentity()
        const headers = new Headers()
        if (token) headers.set(SESSION_HEADER, token)

        const {signal} = this.world
        try {
            const res = await retrying(() => this.client.getMines({}, {headers, signal}), "getMines", signal)
            if (signal.aborted || this.allegiance?.policy?.noBonuses) return
            if (token !== (this.streamToken ?? this.session.heldIdentity())) return
            const mines: Minefield = {countryId: res.countryId, tiles: [...res.tileIds], version: versionOf(res.version)}
            this.bonusCallbacks.forEach(handlers => handlers.onMines(mines))
        } catch (e) {
            if (signal.aborted || (e instanceof ConnectError && e.code === Code.Unimplemented)) return
            console.error("could not read the flag's mines", e)
        }
    }

    // The traps of the flag the server says the caller plays for: no other flag's.
    private async readTraps(): Promise<void> {
        if (this.allegiance?.policy?.noBonuses) {
            this.bonusCallbacks.forEach(handlers => handlers.onTraps({countryId: "", tiles: [], version: {epoch: 0, seq: 0}}))
            return
        }
        const token = this.streamToken ?? this.session.heldIdentity()
        const headers = new Headers()
        if (token) headers.set(SESSION_HEADER, token)

        const {signal} = this.world
        try {
            const res = await retrying(() => this.client.getTraps({}, {headers, signal}), "getTraps", signal)
            if (signal.aborted || this.allegiance?.policy?.noBonuses) return
            if (token !== (this.streamToken ?? this.session.heldIdentity())) return
            const traps: Trapline = {countryId: res.countryId, tiles: [...res.tileIds], version: versionOf(res.version)}
            this.bonusCallbacks.forEach(handlers => handlers.onTraps(traps))
        } catch (e) {
            if (signal.aborted || (e instanceof ConnectError && e.code === Code.Unimplemented)) return
            console.error("could not read the flag's traps", e)
        }
    }

    // A returning player is named from load on, with no Turnstile check.
    private async followIdentity(): Promise<void> {
        const {signal} = this.world
        const token = await this.session.identity()
        if (signal.aborted) return
        if (token && token !== this.streamToken) {
            this.followSession(token)
            return
        }
        await Promise.all([this.readCharges(token), this.readAllegiance(token)])
    }

    private followSession(token: string | undefined): void {
        if (token) this.sessionCallbacks.forEach(callback => callback(token))
        if (this.world.signal.aborted || !token || token === this.streamToken) return

        this.holdMoveStatus(undefined)
        this.streamToken = token
        this.stopListening?.()
        this.stopListening = this.openEventStream()

        void this.readCharges(token)
        // A refused replacement must not recursively trigger another resume through the token listener.
        void this.readAllegiance(token, false)
    }

    private async readRules(): Promise<void> {
        const asked = ++this.rulesAsked
        const {signal} = this.world
        try {
            const res = await retrying(() => this.client.getChargeRules({}, {signal}), "getChargeRules", signal)
            if (signal.aborted || asked !== this.rulesAsked) return
            const rules: BonusRules = {
                blastRadius: res.blastRadius,
                enclosureMaxTiles: res.enclosureMaxTiles,
                spreadClicks: res.spreadClicks,
                storageLimits: storageByKind(res.storageLimits, row => row.limits),
                enclosures: res.enclosures,
                shields: res.shields,
                tileShields: res.tileShields,
                toll: res.tollSteps.map(({share, slowdown}) => ({share, slowdown})),
                ...this.grant,
                enclosuresUnlimited: res.enclosuresUnlimited,
                reach: res.reach,
                knockOut: res.knockOut,
                capitalShieldsFixed: res.capitalShieldsFixed,
                bombsOff: res.bombsOff,
                enclosuresOff: res.enclosuresOff,
                spreadUnlimited: res.spreadUnlimited,
                spreadOff: res.spreadOff,
                ralliesOff: res.ralliesOff,
                refillsOff: res.refillsOff,
                shieldsOff: res.shieldsOff,
                virusesOff: res.virusesOff,
                minesOff: res.minesOff,
                trapsOff: res.trapsOff,
                virusInfections: res.virusInfections,
                refills: res.refills,
                bombs: res.bombs,
                viruses: res.viruses,
                mines: res.mines,
                mineRings: res.mineRings,
                rallies: res.rallies,
                rallyRadius: res.rallyRadius,
                rallyLastsMs: res.rallyLastsMs,
                rallyCost: res.rallyCost,
                traps: res.traps,
                trapClicks: res.trapClicks,
                wavesOff: res.wavesOff,
                waveReach: res.waveReach,
                waveDepth: res.waveDepth,
            }
            this.holdRules(rules)
        } catch (e) {
            if (signal.aborted || (e instanceof ConnectError && e.code === Code.Unimplemented)) return
            console.error("could not read the charge rules", e)
        }
    }

    // Told with planet's rules: until those are read, there are no rules to tell.
    public async refreshGrantRules(): Promise<void> {
        const bonuses = this.bonuses
        if (!bonuses) return

        const {signal} = this.world
        try {
            const res = await retrying(() => bonuses.getGrantRules({}, {signal}), "getGrantRules", signal)
            if (signal.aborted) return
            this.grant = {
                signInRefill: res.signInRefill,
                gatesOn: res.gatesOn,
                openKinds: res.openKinds.flatMap((kind) => chargeKindOf(kind) ?? []),
            }
            if (this.rules && !sameGrant(this.rules, this.grant)) this.holdRules({...this.rules, ...this.grant})
        } catch (e) {
            if (signal.aborted || (e instanceof ConnectError && e.code === Code.Unimplemented)) return
            console.error("could not read the grant rules", e)
        }
    }

    private holdRules(rules: BonusRules): void {
        this.rules = rules
        this.bonusCallbacks.forEach(handlers => handlers.onRules(rules))
    }

    public async refreshCharges(): Promise<void> {
        await this.readCharges(this.streamToken ?? this.session.heldIdentity())
    }

    private async readCharges(token: string | undefined): Promise<void> {
        const asked = ++this.chargesAsked
        const headers = new Headers()
        if (token) headers.set(SESSION_HEADER, token)

        const {signal} = this.world
        try {
            const res = await retrying(() => this.client.getCharges({}, {headers, signal}), "getCharges", signal)
            if (signal.aborted || asked !== this.chargesAsked) return
            if (token !== this.streamToken && token !== this.session.heldIdentity()) return
            this.holdCharges(chargesOfMessage(res.charges))
        } catch (e) {
            if (signal.aborted || (e instanceof ConnectError && e.code === Code.Unimplemented)) return
            console.error("could not read the charges held", e)
        }
    }

    private holdCharges(charges: Charges): void {
        this.charges = charges
        this.bonusCallbacks.forEach(handlers => handlers.onCharges(charges))
    }

    private async readAllegiance(token: string | undefined, canRecover = true): Promise<void> {
        const headers = new Headers()
        if (token) headers.set(SESSION_HEADER, token)
        const asked = ++this.allegianceAsked

        const {signal} = this.world
        try {
            const res = await retrying(() => this.client.getAllegiance({}, {headers, signal}), "getAllegiance", signal)
            if (signal.aborted) return
            if (token !== this.streamToken && token !== this.session.heldIdentity()) return
            const held = allegianceOfMessage(res.allegiance)
            if (!this.holdAllegiance(held, asked)) return
            if (held && token) this.flagged = {token, ready: Promise.resolve()}
        } catch (e) {
            if (signal.aborted || (e instanceof ConnectError && e.code === Code.Unimplemented)) return
            if (canRecover && token && e instanceof ConnectError && e.code === Code.Unauthenticated) {
                // The token listener issues the new read. Keep the last confirmed flag in the meantime.
                await this.session.recoverIdentity?.(token)
                return
            }
            console.error("could not read the flag played for", e)
        }
    }

    public async refreshAllegiance(): Promise<void> {
        await this.readAllegiance(this.streamToken ?? this.session.heldIdentity())
    }

    public async pledgeAllegiance(countryId: string): Promise<void> {
        const token = await this.session.identity()
        if (token) await this.pledge(token, countryId)
    }

    public async pledgeVoid(countryId: string, opening: MapVersion, supporting: boolean): Promise<void> {
        const token = await this.session.identity() ?? await this.session.token()
        if (!token) throw new SessionUnavailableError()
        await this.ensureFlag(token, countryId)
        const headers = new Headers({[SESSION_HEADER]: token})
        try {
            await this.client.pledgeAllegiance({occupation: {opening: openingOf(opening), supporting}}, {headers})
        } catch (error) {
            // A lost reply can still have changed sides. Reconcile without replaying it.
            const held = (await this.heldFor(token))?.occupation
            if (held?.supporting !== supporting || held.opening.epoch !== opening.epoch || held.opening.seq !== opening.seq) throw error
            return
        }
        await this.heldFor(token)
    }

    // The page's flag is the one its clicks are priced for.
    public async claimFlag(): Promise<void> {
        if (this.budgetCountry === "") return
        await this.ensureFlag(await this.session.token(), this.budgetCountry)
    }

    private ensureFlag(token: string | undefined, countryId: string): Promise<void> {
        if (!token) return Promise.resolve()
        if (this.flagged?.token === token) return this.flagged.ready

        const flagged = {token, ready: this.claimFlagFor(token, countryId)}
        this.flagged = flagged
        flagged.ready.catch(() => {
            if (this.flagged === flagged) this.flagged = undefined
        })
        return flagged.ready
    }

    private async claimFlagFor(token: string, countryId: string): Promise<void> {
        if (await this.heldFor(token) === undefined && !eventFlags.has(countryId)) await this.pledge(token, countryId)
    }

    private async heldFor(token: string): Promise<Allegiance | undefined> {
        const headers = new Headers({[SESSION_HEADER]: token})
        const asked = ++this.allegianceAsked
        const res = await retrying(() => this.client.getAllegiance({}, {headers}), "getAllegiance")
        const held = allegianceOfMessage(res.allegiance)
        this.holdAllegiance(held, asked)
        return held
    }

    private async pledge(token: string, countryId: string): Promise<void> {
        const headers = new Headers({[SESSION_HEADER]: token})
        try {
            await retrying(() => this.client.pledgeAllegiance({countryId}, {headers}), "pledgeAllegiance")
        } catch (e) {
            if (e instanceof ConnectError && e.code === Code.Unimplemented) return
            const locked = allegianceDetailOf(e)
            if (!locked) throw e
            this.holdAllegiance(locked)
            throw new AllegianceLockedError(locked, {cause: e})
        }

        await this.heldFor(token)
        this.flagged = {token, ready: Promise.resolve()}
    }

    private holdRefusal(e: unknown): void {
        const locked = allegianceDetailOf(e)
        if (locked) this.holdAllegiance(locked)
    }

    private holdAllegiance(allegiance: Allegiance | undefined, asked = ++this.allegianceAsked): boolean {
        if (asked < this.allegianceHeld) return false
        this.allegianceHeld = asked
        const moved = allegiance?.countryId !== this.allegiance?.countryId
        const changedSide = !!allegiance?.occupation?.supporting !== !!this.allegiance?.occupation?.supporting
        if (changedSide) this.sideRevision++
        this.allegiance = allegiance
        this.allegianceCallbacks.forEach(callback => callback(allegiance))
        if (changedSide) void this.readBudget()
        if (moved || changedSide) {
            void this.readMines()
            void this.readTraps()
        }
        return true
    }

    public listenForAllegiance(callback: (allegiance: Allegiance | undefined) => void): () => void {
        const id = generateUUID()
        this.allegianceCallbacks.set(id, callback)
        callback(this.allegiance)

        return () => this.allegianceCallbacks.delete(id)
    }

    public listenForUpdates(callback: (update: Update) => void): () => void {
        const id = generateUUID()
        this.updateCallbacks.set(id, callback)

        return () => this.updateCallbacks.delete(id)
    }

    public listenForOpenings(callback: (version: MapVersion) => void): () => void {
        const id = generateUUID()
        this.openingCallbacks.set(id, callback)

        // What it missed is older than this, and a read from now on holds it.
        this.flushUpdates()
        if (this.streamVersion) callback(this.streamVersion)

        return () => this.openingCallbacks.delete(id)
    }

    public listenForVoid(callback: (change: VoidPatch) => void): () => void {
        this.voidListeners.add(callback)
        return () => this.voidListeners.delete(callback)
    }

    public listenForHoldings(callback: (change: Counts) => void): () => void {
        const id = generateUUID()
        this.holdingsCallbacks.set(id, callback)
        return () => this.holdingsCallbacks.delete(id)
    }

    public listenForFortifications(callback: (fortification: Fortification) => void): () => void {
        const id = generateUUID()
        this.fortificationCallbacks.set(id, callback)

        return () => this.fortificationCallbacks.delete(id)
    }

    public listenForKnockOuts(callback: (knockOut: KnockOut) => void): () => void {
        const id = generateUUID()
        this.knockOutCallbacks.set(id, callback)

        return () => this.knockOutCallbacks.delete(id)
    }

    public listenForArenaFinishes(callback: (arenaId: string) => void): () => void {
        const id = generateUUID()
        this.finishCallbacks.set(id, callback)

        return () => this.finishCallbacks.delete(id)
    }

    public listenForCutOffs(callback: (cutOff: CutOff) => void): () => void {
        const id = generateUUID()
        this.cutOffCallbacks.set(id, callback)

        return () => this.cutOffCallbacks.delete(id)
    }

    public listenForBonuses(handlers: BonusHandlers): () => void {
        const id = generateUUID()
        this.bonusCallbacks.set(id, handlers)

        if (this.rules) handlers.onRules(this.rules)
        handlers.onCharges(this.charges)

        return () => this.bonusCallbacks.delete(id)
    }

    public listenForGrants(onGranted: (rewards: BonusReward[]) => void): () => void {
        const id = generateUUID()
        this.grantCallbacks.set(id, onGranted)

        return () => this.grantCallbacks.delete(id)
    }

    public listenForSessions(onSession: (token: string) => void): () => void {
        const id = generateUUID()
        this.sessionCallbacks.set(id, onSession)

        return () => this.sessionCallbacks.delete(id)
    }

    public listenForBombs(onDropped: (drop: BombDrop) => void): () => void {
        const id = generateUUID()
        this.bombCallbacks.set(id, onDropped)

        return () => this.bombCallbacks.delete(id)
    }

    // The bomb leaves the hand at once, and comes back unless the server says it holds none.
    public async dropBomb(target: GlobePoint, countryId: string): Promise<void> {
        this.holdCharges({...this.charges, bombs: Math.max(0, this.charges.bombs - 1)})

        try {
            await this.dropRetried(target, countryId)
        } catch (e) {
            this.holdCharges({...this.charges, bombs: e instanceof BonusLostError ? 0 : this.charges.bombs + 1})
            throw e
        }
    }

    private async dropRetried(target: GlobePoint, countryId: string): Promise<void> {
        try {
            await this.drop(target, countryId)
        } catch (e) {
            if (!(e instanceof ConnectError) || e.code !== Code.Unauthenticated) throw asBombError(e)

            this.session.invalidate()

            try {
                await this.drop(target, countryId)
            } catch (retried) {
                throw asBombError(retried)
            }
        }
    }

    private async drop(target: GlobePoint, countryId: string): Promise<void> {
        const sessionToken = await this.session.token()

        const headers = new Headers()
        if (sessionToken) headers.set(SESSION_HEADER, sessionToken)

        try {
            await this.client.dropBomb({target, countryId}, {headers})
            this.followSession(sessionToken)
        } catch (e) {
            this.holdRefusal(e)
            throw e
        }
    }

    public async useRefill(countryId: string): Promise<void> {
        try {
            await this.refill(countryId)
        } catch (e) {
            let error = asRefillError(e)
            if (e instanceof ConnectError && e.code === Code.Unauthenticated) {
                this.session.invalidate()
                try {
                    await this.refill(countryId)
                    return
                } catch (retried) {
                    error = asRefillError(retried)
                }
            }
            if (error instanceof BonusLostError) this.holdCharges({...this.charges, refills: 0})
            throw error
        }
    }

    private async refill(countryId: string): Promise<void> {
        const sessionToken = await this.session.token()

        const headers = new Headers()
        if (sessionToken) headers.set(SESSION_HEADER, sessionToken)

        const res = await this.client.useRefill({countryId}, {headers})
        this.followSession(sessionToken)
        this.anchorBudget(res.budget, countryId)
        this.holdCharges(chargesOfMessage(res.charges))
    }

    // The virus leaves the hand at once, and comes back unless the server says it holds none.
    public async useVirus(tileId: number, countryId: string, target?: VoidTarget): Promise<void> {
        this.holdCharges({...this.charges, viruses: Math.max(0, this.charges.viruses - 1)})

        try {
            await this.infectRetried(tileId, countryId, target)
        } catch (e) {
            this.holdCharges({...this.charges, viruses: e instanceof BonusLostError ? 0 : this.charges.viruses + 1})
            throw e
        }
    }

    private async infectRetried(tileId: number, countryId: string, target?: VoidTarget): Promise<void> {
        try {
            await this.infect(tileId, countryId, target)
        } catch (e) {
            if (!(e instanceof ConnectError) || e.code !== Code.Unauthenticated) throw asVirusError(e)

            this.session.invalidate()

            try {
                await this.infect(tileId, countryId, target)
            } catch (retried) {
                throw asVirusError(retried)
            }
        }
    }

    private async infect(tileId: number, countryId: string, target?: VoidTarget): Promise<void> {
        const sessionToken = await this.session.token()
        await this.ensureFlag(sessionToken, countryId)

        const headers = new Headers()
        if (sessionToken) headers.set(SESSION_HEADER, sessionToken)

        try {
            await this.client.useVirus({tileId, countryId, occupationTarget: target && targetOf(target)}, {headers})
            this.followSession(sessionToken)
        } catch (e) {
            this.holdRefusal(e)
            throw e
        }
    }

    // The mine leaves the hand at once, and comes back unless the server says it holds none.
    public async layMine(tileId: number, countryId: string): Promise<void> {
        this.holdCharges({...this.charges, mines: Math.max(0, this.charges.mines - 1)})

        try {
            await this.layRetried(countryId, asMineError, (headers) => this.client.layMine({tileId, countryId}, {headers}))
        } catch (e) {
            this.holdCharges({...this.charges, mines: e instanceof BonusLostError ? 0 : this.charges.mines + 1})
            throw e
        }
    }

    // The trap leaves the hand at once, and comes back unless the server says it holds none.
    public async layTrap(tileId: number, countryId: string): Promise<void> {
        this.holdCharges({...this.charges, traps: Math.max(0, this.charges.traps - 1)})

        try {
            await this.layRetried(countryId, asTrapError, (headers) => this.client.layTrap({tileId, countryId}, {headers}))
        } catch (e) {
            this.holdCharges({...this.charges, traps: e instanceof BonusLostError ? 0 : this.charges.traps + 1})
            throw e
        }
    }

    private async layRetried(
        countryId: string, asError: (e: unknown) => unknown, send: (headers: Headers) => Promise<unknown>,
    ): Promise<void> {
        try {
            await this.lay(countryId, send)
        } catch (e) {
            if (!(e instanceof ConnectError) || e.code !== Code.Unauthenticated) throw asError(e)

            this.session.invalidate()

            try {
                await this.lay(countryId, send)
            } catch (retried) {
                throw asError(retried)
            }
        }
    }

    private async lay(countryId: string, send: (headers: Headers) => Promise<unknown>): Promise<void> {
        const sessionToken = await this.session.token()
        await this.ensureFlag(sessionToken, countryId)

        const headers = new Headers()
        if (sessionToken) headers.set(SESSION_HEADER, sessionToken)

        try {
            await send(headers)
            this.followSession(sessionToken)
        } catch (e) {
            this.holdRefusal(e)
            throw e
        }
    }

    // The rally leaves the hand at once, and comes back unless the server says it holds none. Its ring is known at once
    // from the answer; the stream tells it again, which changes nothing.
    public async callRally(point: GlobePoint, countryId: string): Promise<Rally> {
        this.holdCharges({...this.charges, rallies: Math.max(0, this.charges.rallies - 1)})

        try {
            const rally = await this.callRetried(point, countryId)
            this.keepRally(rally)
            return rally
        } catch (e) {
            this.holdCharges({...this.charges, rallies: e instanceof BonusLostError ? 0 : this.charges.rallies + 1})
            throw e
        }
    }

    private async callRetried(point: GlobePoint, countryId: string): Promise<Rally> {
        try {
            return await this.call(point, countryId)
        } catch (e) {
            if (!(e instanceof ConnectError) || e.code !== Code.Unauthenticated) throw asRallyError(e)

            this.session.invalidate()

            try {
                return await this.call(point, countryId)
            } catch (retried) {
                throw asRallyError(retried)
            }
        }
    }

    private async call(point: GlobePoint, countryId: string): Promise<Rally> {
        const sessionToken = await this.session.token()
        await this.ensureFlag(sessionToken, countryId)

        const headers = new Headers()
        if (sessionToken) headers.set(SESSION_HEADER, sessionToken)

        try {
            const res = await this.client.callRally({point, countryId}, {headers})
            this.followSession(sessionToken)
            if (!res.rally) throw new Error("a rally called with no rally in the answer")
            return rallyOf(res.rally)
        } catch (e) {
            this.holdRefusal(e)
            throw e
        }
    }

    private keepRally(rally: Rally): void {
        this.rallies.keep(rally)
        this.bonusCallbacks.forEach(handlers => handlers.onRallyCalled(rally))
    }

    // Every rally still on, of every flag: public, so no token.
    private async readRallies(): Promise<void> {
        const {signal} = this.world
        try {
            const res = await retrying(() => this.client.getRallies({}, {signal}), "getRallies", signal)
            if (signal.aborted) return
            const at = budgetNow()
            const rallies = res.rallies.map((rally) => rallyOf(rally, at))
            this.rallies.replace(rallies)
            this.bonusCallbacks.forEach(handlers => handlers.onRallies(rallies))
        } catch (e) {
            if (signal.aborted || (e instanceof ConnectError && e.code === Code.Unimplemented)) return
            console.error("could not read the rallies", e)
        }
    }

    public async placeShield(tileId: number, countryId: string): Promise<void> {
        this.holdCharges({...this.charges, shields: Math.max(0, this.charges.shields - 1)})

        try {
            await this.placeRetried(tileId, countryId)
        } catch (e) {
            this.holdCharges({...this.charges, shields: e instanceof BonusLostError ? 0 : this.charges.shields + 1})
            throw e
        }
    }

    private async placeRetried(tileId: number, countryId: string): Promise<void> {
        try {
            await this.place(tileId, countryId)
        } catch (e) {
            if (!(e instanceof ConnectError) || e.code !== Code.Unauthenticated) throw asShieldError(e)

            this.session.invalidate()

            try {
                await this.place(tileId, countryId)
            } catch (retried) {
                throw asShieldError(retried)
            }
        }
    }

    private async place(tileId: number, countryId: string): Promise<void> {
        const sessionToken = await this.session.token()
        await this.ensureFlag(sessionToken, countryId)

        const headers = new Headers()
        if (sessionToken) headers.set(SESSION_HEADER, sessionToken)

        try {
            const res = await this.client.placeShield({tileId, countryId}, {headers})
            this.followSession(sessionToken)
            this.holdCharges(chargesOfMessage(res.charges))
        } catch (e) {
            this.holdRefusal(e)
            throw e
        }
    }

    public listenForUpdatesBatch(
        callback: (updates: Update[]) => void,
    ): () => void {
        const id = generateUUID()
        this.updateBatchCallbacks.set(id, callback)
        return () => this.updateBatchCallbacks.delete(id)
    }
}

export function virusSpreadOf(event: PlanetEvent): VirusSpread | undefined {
    if (event.event.case !== "virusSpread") return undefined

    const spread = event.event.value
    return {
        virus: spread.virusId,
        countryId: spread.countryId,
        victimCountryId: spread.victimCountryId,
        taken: [...spread.takenTileIds],
        struck: spread.struck.map(({tileId, shields}) => ({tile: tileId, shields})),
        ended: spread.ended,
        version: versionOf(spread.version),
        ...(spread.byAccountId !== "" && {by: spread.byAccountId}),
    }
}

export function minesExplodedOf(event: PlanetEvent): MinesExploded | undefined {
    if (event.event.case !== "minesExploded") return undefined

    const exploded = event.event.value
    return {
        blasts: exploded.blasts.map(({tileId, countryId, takenTileIds, struck}) => ({
            tile: tileId, countryId, taken: [...takenTileIds], struck: struck.map(({tileId, shields}) => ({tile: tileId, shields})),
        })),
        version: versionOf(exploded.version),
    }
}

export function mineLaidOf(event: PlanetEvent): MineLaid | undefined {
    if (event.event.case !== "mineLaid") return undefined

    const laid = event.event.value
    return {countryId: laid.countryId, tile: laid.tileId, version: versionOf(laid.version)}
}

export function trapLaidOf(event: PlanetEvent): TrapLaid | undefined {
    if (event.event.case !== "trapLaid") return undefined

    const laid = event.event.value
    return {countryId: laid.countryId, tile: laid.tileId, version: versionOf(laid.version)}
}

export function trapSprungOf(event: PlanetEvent): TrapSprung | undefined {
    if (event.event.case !== "trapSprung") return undefined

    const sprung = event.event.value
    return {tile: sprung.tileId, countryId: sprung.countryId, clicks: sprung.clicks, yours: sprung.yours}
}

export function enclosureOf(event: PlanetEvent): Enclosure | undefined {
    if (event.event.case !== "tilesEnclosed") return undefined

    const enclosed = event.event.value
    return {
        countryId: enclosed.countryId,
        closingTile: enclosed.closingTileId,
        wall: [...enclosed.wallTileIds],
        filled: [...enclosed.filledTileIds],
        struck: enclosed.struck.map(({tileId, shields}) => ({tile: tileId, shields})),
        version: versionOf(enclosed.version),
        yours: enclosed.yours || undefined,
    }
}

export function takenOf(enclosure: Enclosure): number[] {
    const struck = new Set(enclosure.struck.map(({tile}) => tile))
    return enclosure.filled.filter((tile) => !struck.has(tile))
}

export function fortificationOf(event: PlanetEvent): Fortification | undefined {
    if (event.event.case !== "provinceFortified") return undefined

    const fortified = event.event.value
    return {province: fortified.provinceId, countryId: fortified.countryId, tile: fortified.tileId, version: versionOf(fortified.version)}
}

export function knockOutOf(event: PlanetEvent): KnockOut | undefined {
    if (event.event.case !== "knockOut") return undefined

    const knocked = event.event.value
    return {
        countryId: knocked.countryId,
        byCountryId: knocked.byCountryId,
        tile: knocked.tileId,
        cleared: knocked.clearedTileIds,
        version: versionOf(knocked.version),
    }
}

export function cutOffOf(event: PlanetEvent): CutOff | undefined {
    if (event.event.case !== "cutOff") return undefined

    const cut = event.event.value
    return {
        countryId: cut.countryId,
        byCountryId: cut.byCountryId,
        tile: cut.tileId,
        cleared: cut.clearedTileIds,
        version: versionOf(cut.version),
    }
}

// The refill and the sizes of the charges may have moved, and only a reading says by how much.
export function rulesChanged(event: PlanetEvent): boolean {
    return event.event.case === "rulesChanged"
}

export function spreadOf(event: PlanetEvent): SpreadClick | undefined {
    if (event.event.case !== "tilesSpread") return undefined

    const spread = event.event.value
    return {countryId: spread.countryId, tile: spread.tileId, spread: [...spread.spreadTileIds]}
}

export function grantedOf(event: PlanetEvent): Charges | undefined {
    if (event.event.case !== "chargesGranted") return undefined

    return chargesOfMessage(event.event.value.charges)
}

// What a grant added, each kind as a reward: a kind this build cannot describe is left out.
export function gainedOf(event: PlanetEvent, rules?: BonusRules): BonusReward[] {
    if (event.event.case !== "chargesGranted") return []

    return event.event.value.gained.flatMap(({kind, amount}) => rewardOf(kind, rules, amount) ?? [])
}

export function chargesOfMessage(held: ChargesHeld | undefined): Charges {
    if (!held) return NO_CHARGES

    return {
        refills: held.refills,
        bombs: held.bombs,
        enclosures: held.enclosures,
        spreadClicksLeft: held.spreadClicksLeft,
        ...(held.storageLevels.length && {storageLevels: storageByKind(held.storageLevels, row => row.level)}),
        shields: held.shields,
        viruses: held.viruses,
        mines: held.mines,
        rallies: held.rallies,
        traps: held.traps,
    }
}

export function bombOf(event: PlanetEvent): BombDrop | undefined {
    if (event.event.case !== "bombDropped") return undefined

    const dropped = event.event.value
    return {
        tile: dropped.tileId === 0 ? undefined : dropped.tileId,
        point: {x: dropped.point?.x ?? 0, y: dropped.point?.y ?? 0, z: dropped.point?.z ?? 1},
        countryId: dropped.countryId,
        radius: dropped.radius,
        cleared: dropped.clearedTileIds,
        struck: dropped.struck.map(({tileId, shields}) => ({tile: tileId, shields})),
        version: versionOf(dropped.version),
        ...(dropped.byAccountId !== "" && {by: dropped.byAccountId}),
        ...(dropped.wave && {wave: {
            reach: dropped.wave.reach,
            depth: dropped.wave.depth,
            tiles: dropped.wave.tiles.map(({tileId, afterMs}) => ({tile: tileId, afterMs})),
        }}),
    }
}

export function asBonusError(e: unknown): unknown {
    if (e instanceof SessionUnavailableError) return e

    if (e instanceof ConnectError) {
        if (e.code === Code.NotFound || e.code === Code.Unimplemented) return new BonusLostError({cause: e})
        if (e.code === Code.FailedPrecondition && e.findDetails(BombRefusal).length > 0) return new BombRefusedError({cause: e})
        if (e.code === Code.Unauthenticated) return new SessionUnavailableError({cause: e})
        if (e.code === Code.PermissionDenied) return bannedOf(e) ?? e
    }

    return e
}

function bannedOf(e: ConnectError): BannedError | undefined {
    const refusal = e.findDetails(BanRefusal)[0]
    return refusal && new BannedError(Number(refusal.bannedUntilUnixMs), {cause: e})
}

export function asShieldError(e: unknown): unknown {
    const locked = allegianceDetailOf(e)
    if (locked) return new AllegianceLockedError(locked, {cause: e})
    if (e instanceof ConnectError && e.code === Code.FailedPrecondition) return new ShieldRefusedError({cause: e})

    return asBonusError(e)
}

export function asBombError(e: unknown): unknown {
    const locked = allegianceDetailOf(e)
    if (locked) return new AllegianceLockedError(locked, {cause: e})

    return asBonusError(e)
}

export function asVirusError(e: unknown): unknown {
    const locked = allegianceDetailOf(e)
    if (locked) return new AllegianceLockedError(locked, {cause: e})
    if (e instanceof ConnectError && e.code === Code.FailedPrecondition) {
        if (e.findDetails(VirusRefusal).length > 0) return new VirusRefusedError({cause: e})
        if (e.findDetails(ReachRefusal).length > 0) return new OutOfReachError({cause: e})
        if (e.findDetails(FrozenRefusal).length > 0) return new FrozenError({cause: e})
    }

    return asBonusError(e)
}

export function asMineError(e: unknown): unknown {
    const locked = allegianceDetailOf(e)
    if (locked) return new AllegianceLockedError(locked, {cause: e})
    if (e instanceof ConnectError && e.code === Code.FailedPrecondition) {
        if (e.findDetails(MineRefusal).length > 0) return new MineRefusedError({cause: e})
        if (e.findDetails(FrozenRefusal).length > 0) return new FrozenError({cause: e})
    }

    return asBonusError(e)
}

export function asTrapError(e: unknown): unknown {
    const locked = allegianceDetailOf(e)
    if (locked) return new AllegianceLockedError(locked, {cause: e})
    if (e instanceof ConnectError && e.code === Code.FailedPrecondition) {
        if (e.findDetails(TrapRefusal).length > 0) return new TrapRefusedError({cause: e})
        if (e.findDetails(FrozenRefusal).length > 0) return new FrozenError({cause: e})
    }

    return asBonusError(e)
}

export function asRallyError(e: unknown): unknown {
    const locked = allegianceDetailOf(e)
    if (locked) return new AllegianceLockedError(locked, {cause: e})
    if (e instanceof ConnectError && e.code === Code.FailedPrecondition) {
        if (e.findDetails(RallyRefusal).length > 0) return new RallyRefusedError({cause: e})
        if (e.findDetails(FrozenRefusal).length > 0) return new FrozenError({cause: e})
    }

    return asBonusError(e)
}

// A rally as the wire tells it, its end on the page's clock: the time it had left as it was told.
export function rallyOf(message: RallyMessage, at = budgetNow()): Rally {
    return {
        id: message.rallyId,
        accountId: message.accountId,
        countryId: message.countryId,
        centre: {x: message.point?.x ?? 0, y: message.point?.y ?? 0, z: message.point?.z ?? 0},
        radius: message.radius,
        endsAt: at + message.leftMs,
    }
}

export function rallyCalledOf(event: PlanetEvent): Rally | undefined {
    if (event.event.case !== "rallyCalled") return undefined
    return rallyOf(event.event.value)
}

export function asRefillError(e: unknown): unknown {
    if (e instanceof ConnectError && e.code === Code.FailedPrecondition) return new BankFullError({cause: e})

    return asBonusError(e)
}

const SHARED_BY: Partial<Record<SharedWith, SharedBy>> = {
    [SharedWith.GUESTS]: "guests",
    [SharedWith.NETWORK]: "network",
}

export function priceOf(budget: ClickBudgetMessage): ClickPrice | undefined {
    if (budget.slowdown === 0) return undefined

    return {
        slowdown: budget.slowdown,
        share: budget.share,
        next: budget.nextSlowdown === 0 ? undefined : {share: budget.nextShare, slowdown: budget.nextSlowdown},
    }
}

export function allegianceOfMessage(message: AllegianceMessage | undefined): Allegiance | undefined {
    if (!message || message.countryId === "") return undefined

    const allegiance: Allegiance = {countryId: message.countryId}
    if (message.policy) {
        const {noBonuses, noMissions, noStakes, refillMultiplier} = message.policy
        allegiance.policy = {noBonuses, noMissions, noStakes, refillMultiplier}
    }
    const changeableAt = Number(message.changeableAtUnixMs)
    if (changeableAt !== 0) allegiance.changeableAt = changeableAt
    if (message.locked) allegiance.locked = true
    if (message.closed) allegiance.closed = true
    if (message.occupation?.opening) {
        allegiance.occupation = {opening: versionOf(message.occupation.opening), supporting: message.occupation.supporting,
            changeableAt: Number(message.occupation.changeableAtUnixMs)}
        // A server from before active flags still returns the country kept
        // for the return. Keep it out of the game during a rolling update.
        if (message.occupation.supporting && !message.policy) {
            allegiance.countryId = VOID_FLAG
            allegiance.policy = {noBonuses: true, noMissions: true, noStakes: true, refillMultiplier: 0}
            allegiance.changeableAt = allegiance.occupation.changeableAt || undefined
            delete allegiance.closed
        }
    }
    return allegiance
}

export function allegianceDetailOf(e: unknown): Allegiance | undefined {
    if (!(e instanceof ConnectError) || e.code !== Code.FailedPrecondition) return undefined

    return allegianceOfMessage(e.findDetails(AllegianceMessage)[0])
}

export function moveStatusOf(message?: MoveStatusMessage): MoveStatus | undefined {
    if (!message) return undefined
    const state = {
        [MoveState.AVAILABLE]: "available",
        [MoveState.USED]: "used",
        [MoveState.PAUSED]: "paused",
        [MoveState.EMPTY]: "empty",
    } as const
    if (message.state === MoveState.UNSPECIFIED || !state[message.state]) return undefined
    return {
        state: state[message.state],
        seasonId: message.seasonId,
        tiles: message.tiles,
        allHeldFor: message.allHeldFor || undefined,
        closesAt: Number(message.closesAtUnixMs) || undefined,
        roundEndsAt: Number(message.roundEndsAtUnixMs) || undefined,
        changeableAt: Number(message.changeableAtUnixMs) || undefined,
        offer: message.offer?.countryId ? {countryId: message.offer.countryId, tiles: message.offer.tiles} : undefined,
    }
}

export function arenaFinishedOf(event: PlanetEvent): string | undefined {
    if (event.event.case !== "arenaFinished") return undefined
    return event.event.value.arenaId
}

export function budgetDetailOf(e: unknown): ClickBudgetMessage | undefined {
    if (!(e instanceof ConnectError)) return undefined

    return e.findDetails(ClickBudgetMessage)[0]
}

export function asClickError(e: unknown): unknown {
    if (e instanceof SessionUnavailableError) return e

    const locked = allegianceDetailOf(e)
    if (locked) return new AllegianceLockedError(locked, {cause: e})

    if (e instanceof ConnectError) {
        if (e.code === Code.FailedPrecondition && e.findDetails(FrozenRefusal).length > 0) return new FrozenError({cause: e})
        if (e.code === Code.FailedPrecondition && e.findDetails(ReachRefusal).length > 0) return new OutOfReachError({cause: e})
        if (e.code === Code.ResourceExhausted) return new RateLimitedError({cause: e})
        if (e.code === Code.PermissionDenied) return bannedOf(e) ?? new VPNBlockedError({cause: e})
        if (e.code === Code.Unauthenticated) return new SessionUnavailableError({cause: e})
    }

    return e
}

const MAP_READS_IN_FLIGHT = 8

export function versionOf(version: MapVersionMessage | undefined): MapVersion {
    return {epoch: version?.epoch ?? 0, seq: Number(version?.seq ?? 0)}
}

function openingOf(opening: MapVersion) {
    return {epoch: opening.epoch, seq: BigInt(opening.seq)}
}

function targetOf({opening, born}: VoidTarget) {
    return {opening: openingOf(opening), born}
}

const seedBlocks: Record<SeedBlock, VoidSeedBlock | undefined> = {
    [SeedBlock.UNSPECIFIED]: undefined,
    [SeedBlock.MATURITY]: "maturity",
    [SeedBlock.COMPANION]: "companion",
    [SeedBlock.LOCAL_BIRTH]: "birth",
    [SeedBlock.RECOVERY]: "recovery",
    [SeedBlock.COVER]: "cover",
    [SeedBlock.HELPERS]: "helpers",
}

const advanceResults: Partial<Record<AdvanceFeedback_Result, VoidAdvance["result"]>> = {
    [AdvanceFeedback_Result.PLACED]: "placed",
    [AdvanceFeedback_Result.SHIELD]: "shield",
    [AdvanceFeedback_Result.DEFENCE]: "defence",
    [AdvanceFeedback_Result.WAIT]: "wait",
    [AdvanceFeedback_Result.CLEARED]: "cleared",
    [AdvanceFeedback_Result.BLOCKED]: "blocked",
    [AdvanceFeedback_Result.COVERED]: "covered",
    [AdvanceFeedback_Result.DETACHED]: "detached",
    [AdvanceFeedback_Result.LIMIT]: "limit",
}

function advanceOf(message?: AdvanceFeedback): VoidAdvance | undefined {
    if (!message) return
    const result = advanceResults[message.result]
    if (!result) return
    const patch = message.patch
    return {result, patch: patch?.kind === "void" ? voidPatchOf(patch) : undefined}
}

// Planet owns the map clock, cover and hit targets. Only this adapter
// interprets the Void presentation carried by a matching occupation.
export function voidPatchOf(message: Occupation): VoidPatch {
    const outbreak = Outbreak.fromBinary(message.appearance)
    return {
        version: versionOf(message.version), opening: versionOf(message.opening),
        origin: outbreak.origin, area: message.area, hearts: message.anchors,
        ...(message.advanceCost ? {support: {opening: versionOf(message.opening), cost: message.advanceCost, left: message.advancesLeft}} : {}),
        spore: outbreak.spore, extraSpores: outbreak.extraSpores, sporeInBeats: outbreak.sporeInBeats,
        migration: outbreak.migration, colonies: outbreak.colonies, seedWindow: outbreak.seedWindow,
        counterattackBeats: outbreak.counterattackBeats, remainingBeats: outbreak.remainingBeats,
        paused: message.paused, freed: message.freed, disarmed: message.disarmed,
        cells: message.cells.map(({tileId, born, hp, open, appearance}) => {
            const {core, source, gestation, dying, energyCapacity, contracting, nursery, budding, seeding,
                level, levelProgress, nextLevelTiles, nextLevelBeats, levelHeld, localSource,
                seedBlock, aidFrom, remoteAid, movedFrom} = Tissue.fromBinary(appearance)
            // A pre-upgrade range can still contain a distant sponsor in source.
            return {tileId, born, hp, open, core, source: localSource || source, gestation, dying, energyCapacity,
                contracting, nursery, budding, seeding, level, levelProgress, nextLevelTiles, nextLevelBeats, levelHeld,
                aidFrom, remoteAid, movedFrom, seedBlock: seedBlocks[seedBlock]}
        }),
        routes: message.routesChanged ? message.links : undefined,
    }
}

export function ownershipsOf(res: GetMapResponse, range: TileRange): Ownerships {
    return {
        range, version: versionOf(res.version), bindings: ownerView(res), shields: shieldView(res),
        ...(res.occupation?.kind === "void" ? {worldVoid: voidPatchOf(res.occupation)} : {}),
        knockedOut: res.knockedOut, infected: new Map(res.infected.map(({tileId, virusId}) => [tileId, virusId])),
        seats: new Map(res.seats.map(({tileId, flag}) => [tileId, flag])),
    }
}

export function countsOf(message: GetHoldingsResponse | HoldingsChanged): Counts {
    return {
        version: versionOf(message.version),
        countries: new Map(message.countries.map(({countryId, tiles}) => [countryId, tiles])),
        landmasses: new Map(message.landmasses.map((row: LandmassHoldings) => [
            row.landmassId, new Map(row.holdings.map(({countryId, tiles}) => [countryId, tiles])),
        ])),
        provinces: new Map(message.provinces.map((row: ProvinceHoldings) => [
            row.provinceId, new Map(row.holdings.map(({countryId, tiles}) => [countryId, tiles])),
        ])),
    }
}

export function holdingsChangeOf(event: PlanetEvent): Counts | undefined {
    return event.event.case === "holdingsChanged" ? countsOf(event.event.value) : undefined
}

export function heartbeatOf(event: PlanetEvent): MapVersion | undefined {
    return event.event.case === "heartbeat" ? versionOf(event.event.value.version) : undefined
}

// The board a stream opens on, as its first heartbeat names it: empty on the heartbeats after.
export function openingBoardOf(event: PlanetEvent): string {
    return event.event.case === "heartbeat" ? event.event.value.board : ""
}

// A live batch is consumed once, in tile order. Protobuf bytes can start at an odd byte offset.
function ownerView({tiles, startTileId, codes}: GetMapResponse): Ownerships["bindings"] {
    const data = new DataView(tiles.buffer, tiles.byteOffset, tiles.byteLength)
    return {
        get(tile) {
            const offset = (tile - startTileId) * 2
            if (offset < 0 || offset + 1 >= data.byteLength) return undefined
            const code = data.getUint16(offset, true)
            return code === 0 ? undefined : codes[code]
        },
    }
}

function shieldView(res: GetMapResponse): Ownerships["shields"] {
    const {denseShields, startTileId} = res
    if (denseShields.length === 0) return new Map(res.shields.map(({tileId, shields}) => [tileId, shields]))
    if (denseShields.length * 2 !== res.tiles.length) throw new Error("map has different numbers of owners and shields")
    return {get: (tile) => denseShields[tile - startTileId] || undefined}
}

// A replay keeps and iterates its opening, independently of the response buffer.
export function bindingsOf(res: GetMapResponse): Map<number, string> {
    const owners = ownerView(res)
    const bindings = new Map<number, string>()
    for (let i = 0; i < res.tiles.length / 2; i++) {
        const tile = res.startTileId + i
        const code = owners.get(tile)
        if (code !== undefined) bindings.set(tile, code)
    }

    return bindings
}

export function shieldsOf(res: GetMapResponse): Map<number, number> {
    const shields = shieldView(res)
    if (shields instanceof Map) return shields
    const opening = new Map<number, number>()
    for (let i = 0; i < res.denseShields.length; i++) {
        const tile = res.startTileId + i
        const count = shields.get(tile)
        if (count !== undefined) opening.set(tile, count)
    }
    return opening
}

export function updateOf(event: PlanetEvent): Update | undefined {
    if (event.event.case !== "tileUpdate") return undefined

    const update = event.event.value
    return {
        tile: update.tileId,
        previousCountry: update.previousCountryId === "" ? undefined : update.previousCountryId,
        newCountry: update.countryId === "" ? undefined : update.countryId,
        clicked: update.clicked,
        shields: update.shields,
        version: versionOf(update.version),
        ...(update.byAccountId !== "" && {by: update.byAccountId}),
    }
}
