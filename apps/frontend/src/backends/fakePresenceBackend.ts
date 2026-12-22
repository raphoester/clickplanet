import {FAKE_YOU, fakeAccountId} from "./fakeAccounts.ts"
import {OWN_GUEST_NAME} from "./fakeChatBackend.ts"
import {compareRosterEntries} from "../domain/roster.ts"
import {Badge} from "./badges.ts"
import {Nameplate} from "./nameplates.ts"
import {NameColor, PastName, Player, PlayerReader, Presence, PresenceBackend, RosterEntry, RosterEvent} from "./player.ts"
import {
    CountryTiles,
    TakesByCountry,
    PlayerLevel,
    PlayerTitle,
    Progress,
    ProgressionEvents,
    ProgressionListener,
    ProgressReader,
    TitleDashboard,
    XpSource,
} from "./progression.ts"
import {TileClicker} from "./backend.ts"
import {fakeLevelOf, fakeXpOf} from "./fakeLevels.ts"

const SHIFT_MS = 25_000

const TICK_MS = 1_000

const OWN_KEY = "0"

type FakeRank = {id: string, name: string, threshold: number}

const amount = new Intl.NumberFormat("en")

const inWords = new Intl.NumberFormat("en", {notation: "compact", compactDisplay: "long"})

type Measure = "tiles" | "streak" | "fish" | "voidHits"

type Reached = Record<Measure, number>

const TRACKS: {id: string, name: string, measure: Measure, feat: (n: number) => string, ranks: FakeRank[]}[] = [
    {id: "conquest", name: "Conquest", measure: "tiles", feat: (n) => `Took ${amount.format(n)} tiles`, ranks: [
        {id: "settler", name: "Settler", threshold: 100},
        {id: "raider", name: "Raider", threshold: 1_000},
        {id: "warlord", name: "Warlord", threshold: 10_000},
        {id: "conqueror", name: "Conqueror", threshold: 100_000},
        {id: "warmaster", name: "Warmaster", threshold: 1_000_000},
    ]},
    {id: "devotion", name: "Devotion", measure: "streak", feat: (n) => `Played ${amount.format(n)} days in a row`, ranks: [
        {id: "loyal", name: "Loyal", threshold: 7},
        {id: "devoted", name: "Devoted", threshold: 30},
        {id: "unbroken", name: "Unbroken", threshold: 100},
    ]},
    {id: "fish", name: "Fish", measure: "fish", feat: (n) => `Fried ${inWords.format(n)} fish`, ranks: [
        {id: "fisherman", name: "Fisherman", threshold: 1_000_000_000},
        {id: "fish_killer", name: "Fish Killer", threshold: 100_000_000_000},
        {id: "fish_terminator", name: "Fish Terminator", threshold: 1_000_000_000_000},
        {id: "sushi_boss", name: "Sushi Boss", threshold: 10_000_000_000_000},
    ]},
    {id: "void", name: "The Void", measure: "voidHits", feat: (n) => `Unlocks at ${amount.format(n)} direct ${n === 1 ? "hit" : "hits"} on the Void`, ranks: [
        {id: "void_scout", name: "Void Scout", threshold: 500},
        {id: "void_striker", name: "Void Striker", threshold: 5_000},
        {id: "void_hunter", name: "Void Hunter", threshold: 50_000},
        {id: "void_slayer", name: "Void Slayer", threshold: 250_000},
        {id: "void_reaper", name: "Void Reaper", threshold: 1_500_000},
    ]},
]

const OG_TITLE: PlayerTitle = {id: "og", name: "OG", feat: "Joined before November 2026"}

export function rankedTitle(trackIndex: number, rankIndex: number): PlayerTitle {
    const track = TRACKS[trackIndex]
    const rank = track.ranks[rankIndex]
    return {
        id: rank.id,
        name: rank.name,
        rank: {trackId: track.id, trackName: track.name, number: rankIndex + 1, count: track.ranks.length},
        feat: track.feat(rank.threshold),
    }
}

function shownTitles(reached: Reached, createdAt: number): PlayerTitle[] {
    const shown = createdAt < Date.UTC(2026, 10, 1) ? [OG_TITLE] : []
    TRACKS.forEach((track, trackIndex) => {
        const highest = track.ranks.filter((rank) => reached[track.measure] >= rank.threshold).length - 1
        if (highest >= 0) shown.push(rankedTitle(trackIndex, highest))
    })
    return shown
}

// The tracks as the dashboard of a player that reached so far on each measure, every rank earned up to there.
function dashboardOf(reached: Reached, titles: PlayerTitle[]): TitleDashboard {
    const tracks = TRACKS.map((track, trackIndex) => {
        const progress = reached[track.measure]
        return {
            id: track.id, name: track.name, progress,
            steps: track.ranks.map((rank, rankIndex) => ({
                title: rankedTitle(trackIndex, rankIndex), threshold: rank.threshold, earned: progress >= rank.threshold,
            })),
        }
    })
    return {worn: titles.find((title) => title.rank) ?? titles[0], wearable: titles, tracks}
}

// A roster line and the streak its badge shows.
type FakePlayer = RosterEntry & {streak: number}

// The signed-in player of the fake: not in the roster, but with a career, so its profile has something to show.
const YOU: FakePlayer = {key: "you", accountId: FAKE_YOU, name: "you", countryCode: "fr", guest: false, admin: false, color: NameColor.UNSPECIFIED, streak: 9}

const PLAYERS: FakePlayer[] = [
    {key: "1", accountId: fakeAccountId("Ana"), name: "Ana", countryCode: "fr", guest: false, admin: true, color: NameColor.PINK, streak: 12},
    {key: "2", accountId: fakeAccountId("kiran_07"), name: "kiran_07", countryCode: "in", guest: false, admin: false, color: NameColor.UNSPECIFIED, streak: 3},
    {key: "3", accountId: fakeAccountId("Mateus"), name: "Mateus", countryCode: "br", guest: false, admin: false, color: NameColor.TEAL, streak: 1},
    {key: "4", accountId: fakeAccountId("zoe_nz"), name: "zoe_nz", countryCode: "nz", guest: false, admin: false, color: NameColor.VIOLET, streak: 41},
    {key: "5", accountId: fakeAccountId("guest_91aa3d"), name: "guest_91aa3d", countryCode: "de", guest: true, admin: false, color: NameColor.UNSPECIFIED, streak: 0},
    {key: "6", accountId: fakeAccountId("guest_aa1290"), name: "guest_aa1290", countryCode: "jp", guest: true, admin: false, color: NameColor.UNSPECIFIED, streak: 0},
    {key: "7", accountId: fakeAccountId("guest_3b7f02"), name: "guest_3b7f02", countryCode: "us", guest: true, admin: false, color: NameColor.UNSPECIFIED, streak: 0},
    {key: "8", accountId: fakeAccountId("guest_7e21c9"), name: "guest_7e21c9", countryCode: "ng", guest: true, admin: false, color: NameColor.UNSPECIFIED, streak: 0},
]

export class FakePresenceBackend implements PresenceBackend, PlayerReader, ProgressReader, ProgressionListener {
    private own?: {presence: Presence, at: number}
    // The title the signed-in player chose to wear, if any.
    private ownChoice?: string
    // The signed-in player's XP: giveXp() and each take add to it.
    private ownXp?: number
    // The first take of each UTC day is worth a day played, even across a checkout.
    private tookOn?: string
    // The signed-in player's streak: the day's first take adds one, as the server's.
    private ownStreak = YOU.streak
    // The signed-in player's streak freezes held, and the days they kept on its streak.
    private ownFreezes = 1
    private ownFrozen: string[] = []
    private broken?: {lostOn: string, days: number, lastDay: number, frozen: string[]}
    // The days missDays() moved the fake's today on by, so each one freezes days of its own.
    private daysPassed = 0
    private readonly listeners = new Set<ProgressionEvents>()

    constructor(private readonly now: () => number = () => Date.now()) {
    }

    public heldSession(): string | undefined {
        return "fake-session"
    }

    public heldIdentity(): string | undefined {
        return "fake-session"
    }

    public async announce(presence: Presence): Promise<boolean> {
        this.own = {presence, at: this.now()}
        return true
    }

    public leave(): void {
        this.own = undefined
    }

    // Whether a page heard it: only a signed-in one listens.
    public earnTitle(id = "conqueror"): boolean {
        const trackIndex = TRACKS.findIndex((track) => track.ranks.some((rank) => rank.id === id))
        const title = trackIndex === -1
            ? OG_TITLE
            : rankedTitle(trackIndex, TRACKS[trackIndex].ranks.findIndex((rank) => rank.id === id))
        this.listeners.forEach((listener) => listener.titleEarned(title))
        return this.listeners.size > 0
    }

    // As the server: the XP counted, told as gained, then one level_reached for a jump of any size. Whether a page heard
    // a raise.
    public giveXp(xp: number, source: XpSource = "missionsDone"): {level: PlayerLevel, heard: boolean} {
        return this.gain([{source, xp}])
    }

    // Each take is 1 XP, and the page's first one is the day's first take too.
    public counting(clicker: TileClicker): TileClicker {
        return {
            clickTile: async (tileId, countryId, switches) => {
                await clicker.clickTile(tileId, countryId, switches)
                const today = utcDayOf(this.now())
                const day = this.tookOn === today ? [] : [{source: "daysPlayed" as const, xp: 100}]
                if (this.tookOn !== today) this.ownStreak++
                this.tookOn = today
                this.gain([{source: "tilesTaken", xp: 1}, ...day])
            },
        }
    }

    // As the server reads the streak on the day after days missed: the freezes held keep them all, used, or it reads 0
    // and keeps the freezes. The page reads it once its own badge is read again.
    public missDays(days: number): {streak: number, freezesHeld: number} {
        const missed = Array.from({length: days}, (_, i) => utcDayOf(this.now() + (this.daysPassed + i + 1) * DAY_MS))
        this.daysPassed += days + 1
        this.tookOn = undefined
        this.broken = undefined
        if (days <= this.ownFreezes) {
            this.ownFreezes -= days
            this.ownFrozen.push(...missed)
            this.ownStreak += days
        } else {
            // Put the simulated gap immediately before the real UTC day so the shop's countdown runs on its clock.
            const lastDay = Date.parse(utcDayOf(this.now())) - (days + 1) * DAY_MS
            if (this.ownStreak >= 2) {
                this.broken = {lostOn: utcDayOf(lastDay + (this.ownFreezes + 2) * DAY_MS),
                    days: this.ownStreak, lastDay, frozen: this.ownFrozen}
            }
            this.ownStreak = 0
            this.ownFrozen = []
        }
        return {streak: this.ownStreak, freezesHeld: this.ownFreezes}
    }

    public lostStreak(accountId: string) {
        if (accountId !== FAKE_YOU || !this.broken) return
        const {days, lostOn} = this.broken
        return {days, lostOn}
    }

    public repairStreak(accountId: string, lostOn: string, agreedAt: number): boolean {
        const lost = this.broken
        if (accountId !== FAKE_YOU || !lost || lost.lostOn !== lostOn) return false
        const delivery = Math.max(agreedAt, this.now())
        if (delivery >= Date.parse(lostOn) + 2 * DAY_MS) return false
        const through = this.tookOn ? Date.parse(this.tookOn) : Date.parse(utcDayOf(delivery)) - DAY_MS
        this.ownStreak = lost.days + (through - lost.lastDay) / DAY_MS
        this.ownFrozen = lost.frozen
        this.broken = undefined
        return true
    }

    // As a purchase's grant: all of them kept, or none when the account would hold more than the cap. Answers how many
    // were kept.
    public grantFreezes(freezes: number): number {
        if (this.ownFreezes + freezes > FAKE_FREEZES_HELD) return 0
        this.ownFreezes += freezes
        this.checkCoverage()
        return freezes
    }

    // As the operator's GrantFreezes, but kept to the cap rather than refused.
    public giveFreezes(freezes: number): number {
        this.ownFreezes = Math.min(FAKE_FREEZES_HELD, this.ownFreezes + freezes)
        this.checkCoverage()
        return this.ownFreezes
    }

    // Until the first take fixes the loss, a new freeze can still cover the gap and make a repair unnecessary.
    private checkCoverage() {
        const lost = this.broken
        if (!lost || this.tookOn) return
        const missed = (Date.parse(utcDayOf(this.now())) - lost.lastDay) / DAY_MS - 1
        if (missed > this.ownFreezes) {
            lost.lostOn = utcDayOf(lost.lastDay + (this.ownFreezes + 2) * DAY_MS)
            return
        }
        this.ownStreak = lost.days + missed
        this.ownFrozen = [...lost.frozen, ...Array.from({length: missed}, (_, i) => utcDayOf(lost.lastDay + (i + 1) * DAY_MS))]
        this.ownFreezes -= missed
        this.broken = undefined
    }

    private gain(gains: {source: XpSource, xp: number}[]): {level: PlayerLevel, heard: boolean} {
        const before = this.ownLevel()
        const counted = gains.map(({source, xp}) => ({source, xp: Math.max(0, Math.floor(xp))})).filter(({xp}) => xp > 0)
        this.ownXp = before.xp + counted.reduce((sum, {xp}) => sum + xp, 0)
        const level = this.ownLevel()
        if (counted.length > 0) this.listeners.forEach((listener) => listener.xpGained({gains: counted, level}))
        if (level.level === before.level) return {level, heard: false}
        this.listeners.forEach((listener) => listener.levelReached(level))
        return {level, heard: this.listeners.size > 0}
    }

    public ownLevel(): PlayerLevel {
        return fakeLevelOf(this.ownXp ?? this.career(YOU).xp)
    }

    public listenForProgression(on: ProgressionEvents): () => void {
        this.listeners.add(on)
        return () => this.listeners.delete(on)
    }

    public listenForRoster(onEvent: (event: RosterEvent) => void): () => void {
        let shown = this.roster()
        onEvent({kind: "roster", entries: shown})

        const timer = setInterval(() => {
            const next = this.roster()
            for (const entry of shown) {
                if (!next.some((e) => e.key === entry.key)) onEvent({kind: "left", key: entry.key})
            }
            for (const entry of next) {
                const was = shown.find((e) => e.key === entry.key)
                if (!was || JSON.stringify(was) !== JSON.stringify(entry)) onEvent({kind: "entry", entry})
            }
            shown = next
        }, TICK_MS)
        return () => clearInterval(timer)
    }

    private roster(): RosterEntry[] {
        const now = this.now()
        const entries = PLAYERS
            .filter((_, index) => onShift(index, now))
            .map(rosterEntryOf)

        if (this.own && now - this.own.at < 90_000) {
            const {countryCode} = this.own.presence
            entries.push({
                key: OWN_KEY, accountId: fakeAccountId(OWN_GUEST_NAME), name: OWN_GUEST_NAME, countryCode,
                guest: true, admin: false, color: NameColor.UNSPECIFIED,
            })
        }

        return entries.sort(compareRosterEntries)
    }

    public async player(accountId: string): Promise<Player | undefined> {
        const player = playerOf(accountId)
        if (!player) return undefined
        if (player.guest) return {name: player.name, guest: true, admin: false, color: NameColor.UNSPECIFIED, pastNames: []}
        const {createdAt, pastNames, lastSeenAt} = this.career(player)
        return {name: player.name, guest: false, admin: player.admin, color: player.color, createdAt, pastNames, lastSeenAt}
    }

    public async progress(accountId: string): Promise<Progress | undefined> {
        const player = playerOf(accountId)
        if (!player || player.guest) return undefined

        const career = this.career(player)
        return {
            tilesTaken: career.tilesTaken,
            streakCurrent: player === YOU ? this.ownStreak : player.streak,
            streakBest: career.streakBest,
            freezesHeld: player === YOU ? this.ownFreezes : 0,
            freezeLimit: FAKE_FREEZES_HELD,
            freezeSlots: player === YOU ? Math.max(0, FAKE_FREEZES_HELD - this.ownFreezes) : undefined,
            frozenDays: player === YOU ? [...this.ownFrozen] : [],
            lastPlayedDay: career.lastPlayedDay,
            titles: career.titles,
            wornTitle: player === YOU ? this.ownWorn() : career.wornTitle,
            playsFor: career.playsFor.slice(0, SHOWN_COUNTRIES),
            playsAgainst: career.playsAgainst.slice(0, SHOWN_COUNTRIES),
            level: player === YOU ? this.ownLevel() : fakeLevelOf(career.xp),
        }
    }

    // What GetBadges answers for an account: the streak and the title its roster line, its card and its messages
    // show. Undefined for an account this fake does not know.
    public badgeOf(accountId: string): Badge | undefined {
        if (accountId === fakeAccountId(OWN_GUEST_NAME)) return {streak: 0}
        if (accountId === FAKE_YOU) return {streak: this.ownStreak, wornTitle: this.ownWorn()}
        const player = PLAYERS.find((p) => p.accountId === accountId)
        if (!player) return undefined
        if (player.guest) return {streak: 0}
        return {streak: player.streak, wornTitle: this.career(player).wornTitle}
    }

    // What GetNameplates answers for an account: the name, color and crown its roster line and its messages show.
    public nameplateOf(accountId: string): Nameplate | undefined {
        if (accountId === fakeAccountId(OWN_GUEST_NAME)) return {name: OWN_GUEST_NAME, color: NameColor.UNSPECIFIED, admin: false, guest: true}
        const player = playerOf(accountId)
        return player && {name: player.name, color: player.color, admin: player.admin, guest: player.guest}
    }

    public ownDashboard(): TitleDashboard {
        const career = this.career(YOU)
        return {...dashboardOf(career.reached, career.titles), worn: this.ownWorn()}
    }

    // WearTitle, for the signed-in player: it answers the title worn now.
    public wear(id: string): PlayerTitle | undefined {
        if (this.career(YOU).titles.some((title) => title.id === id)) this.ownChoice = id
        return this.ownWorn()
    }

    private ownWorn(): PlayerTitle | undefined {
        const {titles, wornTitle} = this.career(YOU)
        return titles.find((title) => title.id === this.ownChoice) ?? wornTitle
    }

    public ownTakesByCountry(): TakesByCountry {
        const {playsFor, playsAgainst} = this.career(YOU)
        return {playsFor, playsAgainst}
    }

    private career(player: FakePlayer) {
        const seed = [...player.name].reduce((sum, c) => sum * 31 + c.charCodeAt(0), 7) >>> 0
        const tilesTaken = seed % 25_000
        const streakBest = player.streak + seed % 40
        const createdAt = this.now() - (1 + seed % 200) * 86_400_000
        const lastPlayedDay = new Date(this.now() - (player.streak > 0 ? 0 : 1 + seed % 30) * 86_400_000).toISOString().slice(0, 10)
        const lastSeenAt = fakeLastSeenAt(seed, this.now())
        const reached = {tiles: tilesTaken, streak: streakBest, fish: (seed % 300) * 1_000_000_000, voidHits: seed % 75_000}
        const titles = shownTitles(reached, createdAt)
        return {
            tilesTaken, streakBest, reached, createdAt, lastPlayedDay, titles, wornTitle: titles.find((title) => title.rank) ?? titles[0],
            xp: fakeXpOf(seed),
            pastNames: fakePastNames(seed, this.now()),
            lastSeenAt,
            playsFor: countryTilesOf([player.countryCode, ...rivals(player.countryCode, seed, seed % 4)], tilesTaken, 6),
            playsAgainst: countryTilesOf(rivals(player.countryCode, seed >>> 3, 2 + seed % 9), Math.floor(tilesTaken * 0.7), 2),
        }
    }
}

const SHOWN_COUNTRIES = 3

const DAY_MS = 86_400_000

// progression's streak.freezesHeld in its default rule set.
const FAKE_FREEZES_HELD = 2

function utcDayOf(at: number): string {
    return new Date(at).toISOString().slice(0, 10)
}

const FAKE_PAST_NAMES = ["BraveFox42", "QuietOwl17", "Nova_8", "Tiny Comet", "RedPanda61", "Kartograf"]

// Up to three names left, a little over a week apart, newest first.
function fakePastNames(seed: number, now: number): PastName[] {
    return Array.from({length: seed % 4}, (_, i) => ({
        name: FAKE_PAST_NAMES[(seed + i * 5) % FAKE_PAST_NAMES.length],
        leftAt: now - (2 + i * 9) * 86_400_000,
    }))
}

function playerOf(accountId: string): FakePlayer | undefined {
    return accountId === FAKE_YOU ? YOU : PLAYERS.find((p) => p.accountId === accountId)
}

function rosterEntryOf({key, accountId, name, countryCode, guest, admin, color}: FakePlayer): RosterEntry {
    return {key, accountId, name, countryCode, guest, admin, color}
}

const RIVALS = ["de", "es", "it", "gb", "be", "pt", "nl", "pl", "br", "us", "jp", "in", "ru", "ca", "mx", "ch"]

function rivals(own: string, seed: number, count: number): string[] {
    const others = RIVALS.filter((code) => code !== own)
    return Array.from({length: count}, (_, i) => others[(seed + i * 7) % others.length])
}

function countryTilesOf(countries: string[], tiles: number, steepness: number): CountryTiles[] {
    const weights = countries.map((_, i) => 1 / steepness ** i)
    const total = weights.reduce((sum, weight) => sum + weight, 0)
    return countries
        .map((countryCode, i) => ({countryCode, tiles: Math.max(1, Math.round(tiles * weights[i] / total))}))
        .filter((country) => tiles > 0 && country.tiles > 0)
}

function onShift(index: number, now: number): boolean {
    return Math.floor(now / SHIFT_MS + index * 0.7) % 3 !== 0
}

// Minutes, hours or days ago, and none for one player in five, which falls back to its last day played.
function fakeLastSeenAt(seed: number, now: number): number | undefined {
    switch ((seed >>> 7) % 5) {
        case 0:
            return now - (1 + seed % 50) * 60_000
        case 1:
            return now - (1 + seed % 20) * 3_600_000
        case 2:
            return now - (1 + seed % 10) * 86_400_000
        case 3:
            return now - 20_000
        default:
            return undefined
    }
}
