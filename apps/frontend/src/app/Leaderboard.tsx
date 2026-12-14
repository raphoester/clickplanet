import "./Leaderboard.css"
import {PointerEvent, ReactNode, RefObject, useEffect, useId, useLayoutEffect, useRef, useState} from "react";
import {Country} from "../domain/countries.ts";
import {LeaderboardEntry} from "../domain/leaderboard.ts";
import {CountryLine, countryLines, CountryOrder, Ranks, scoringNow, shownOrder} from "../domain/race.ts";
import {sharePercent} from "../domain/territory.ts";
import {Figure, FIGURES, GUIDE_MS, TAP_HINT_MS} from "./boardFigures.ts";
import {DELTA_HOLD_MS, NO_TILE_DELTAS, TileDelta, TileDeltas} from "../domain/tileDeltas.ts";
import Bubble from "@clickplanet/ui/Bubble.tsx";
import ScrollArea from "@clickplanet/ui/ScrollArea.tsx";
import CountryFlag from "./components/CountryFlag.tsx";
import {ChevronIcon, SwordsIcon, TrendIcon} from "@clickplanet/ui/icons.tsx";
import RankCoin from "@clickplanet/ui/RankCoin.tsx";
import {useBoardGuide} from "./boardGuideStore.ts";
import {useCompact} from "./compact.ts";
import {useStanding} from "./knockout/standingStore.ts";
import {useRace} from "./standings/raceStore.ts";
import {useNameFit} from "./standings/nameFit.ts";
import {Key} from "../i18n/translator.ts";
import {t, translator} from "../i18n/page.ts";
import {rich} from "../i18n/rich.tsx";

type LeaderboardProps = {
    tilesCount: number,
    data: LeaderboardEntry[],
    deltas?: TileDeltas,
    highlight?: Country,
    anthem?: ReactNode,
    order?: CountryOrder,
    onOrder?: (order: CountryOrder) => void,
}

type Shown = {figure: Figure, at: "head" | "leader", ms?: number, guide?: boolean}

export default function Leaderboard(props: LeaderboardProps) {
    const titleId = useId()
    const deltas = props.deltas ?? NO_TILE_DELTAS
    // A phone has no room for earth-2's six-digit counts beside the names: the table writes them short.
    const short = useCompact()
    const race = useRace((standings) => standings.race)
    const battle = race?.battle
    const gaining = scoringNow(race) !== undefined
    // The battle's set plays the knock-out: scoring places the flags still in first.
    const knockOut = useStanding((store) => store.standing !== undefined) && battle !== undefined
    const order = shownOrder(race, props.order)
    // A day and a battle place the sum of each country's two ranks: ordered by it, the board shows them. A knock-out
    // places the flags still in first, so the sums of all of them would not add up to its order.
    const explained = order === "today" && !knockOut
    const [leader, ...rest] = countryLines(props.data, race, order)
    const [shown, setShown] = useState<Shown>()
    const [guiding, setGuiding] = useState(false)
    const {guided, markGuided} = useBoardGuide()

    if (race && rest.length > 0 && !guided && !guiding) {
        setGuiding(true)
        // On the leader's points, above the whole card: it hides neither the leader nor the heads.
        setShown({figure: "points", at: "leader", ms: GUIDE_MS, guide: true})
    }

    useEffect(() => {
        if (guiding) markGuided()
    }, [guiding, markGuided])

    useEffect(() => {
        if (shown?.ms === undefined) return
        const timer = setTimeout(() => setShown(undefined), shown.ms)
        return () => clearTimeout(timer)
    }, [shown])

    // A bubble open, a touch anywhere puts it away, its own head included. A mouse's bubble follows the mouse.
    const open = shown !== undefined
    useEffect(() => {
        if (!open) return
        const away = (event: globalThis.PointerEvent) => {
            if (event.pointerType !== "mouse") setShown(undefined)
        }
        document.addEventListener("pointerdown", away, true)
        return () => document.removeEventListener("pointerdown", away, true)
    }, [open])

    const hint = (figure: Figure, at: Shown["at"]) => ({
        figure,
        open: shown?.figure === figure && shown.at === at,
        guide: shown?.figure === figure && shown.at === at && shown.guide === true,
        onShow: (timed: boolean) => setShown({figure, at, ms: timed ? TAP_HINT_MS : undefined}),
        onHide: () => setShown((now) => now?.figure === figure && now.at === at && now.ms === undefined ? undefined : now),
        onLost: () => setShown((now) => now?.figure === figure && now.at === at ? undefined : now),
    })

    const onOrder = race ? props.onOrder : undefined
    const sort = (by: CountryOrder): Sort | undefined => onOrder && {on: order === by, pick: () => onOrder(by)}
    const sorted = (by: CountryOrder) => onOrder && order === by ? "descending" : undefined
    const sortToday = gaining ? sort("today") : undefined

    return <section className="leaderboard" aria-labelledby={titleId}>
        <h2 className="sr-only" id={titleId}>{t("board.leaderboard")}</h2>

        {leader && <LeaderFrame line={leader}
                                ranks={explained ? leader.ranks : undefined}
                                scored={race !== undefined}
                                battle={battle !== undefined}
                                tilesCount={props.tilesCount}
                                delta={deltas.get(leader.country.code)}
                                isPlayer={leader.country.code === props.highlight?.code}
                                anthem={props.anthem}
                                hint={(figure) => hint(figure, "leader")}/>}

        {rest.length > 0 && <ScrollArea className="leaderboard-table-container">
            <table className="leaderboard-table">
                <thead>
                <tr>
                    <th className="leaderboard-table-head leaderboard-table-rank" scope="col">{t("board.headRank")}</th>
                    <th className="leaderboard-table-head" scope="col">{t("board.headCountry")}</th>
                    <th className="leaderboard-table-head leaderboard-table-number leaderboard-table-tiles" scope="col"
                        aria-sort={sorted("tiles")}>
                        <Hint {...hint("tiles", "head")} sort={sort("tiles")}>{t("board.headTiles")}</Hint>
                    </th>
                    {gaining && <th className="leaderboard-table-head leaderboard-table-number leaderboard-table-gain" scope="col"
                                    aria-sort={sorted(battle ? "taken" : "gain")}>
                        {battle
                            ? <Hint {...hint("taken", "head")} sort={sort("taken")}>{t("board.headTaken")}</Hint>
                            : <Hint {...hint("gained", "head")} sort={sort("gain")}>{t("board.headGained")}</Hint>}
                    </th>}
                    {race && <>
                        <th className="leaderboard-table-head leaderboard-table-number leaderboard-table-points" scope="col"
                            aria-sort={sorted("points")}>
                            <Hint {...hint("points", "head")} sort={sort("points")}>{t("board.headPoints")}</Hint>
                        </th>
                        <th className="leaderboard-table-head leaderboard-table-today" scope="col"
                            aria-sort={sorted("today")}>
                            {battle
                                ? <Hint {...hint(knockOut ? "battleKnockOut" : "battle", "head")} sort={sortToday} className="leaderboard-battle">
                                    <span className="leaderboard-battle-sign">
                                        {rich("board.headBattle", {
                                            icon: <SwordsIcon size={12}/>,
                                            hidden: (children) => <span className="sr-only">{children}</span>,
                                            times: battle.times,
                                        })}
                                    </span>
                                </Hint>
                                : <Hint {...hint("today", "head")} sort={sortToday}>{t("board.headToday")}</Hint>}
                        </th>
                    </>}
                </tr>
                </thead>

                <tbody>
                {rest.map((line, index) => {
                    const isPlayer = line.country.code === props.highlight?.code
                    const delta = deltas.get(line.country.code)
                    return <tr key={line.country.code}
                               className={isPlayer ? "leaderboard-entry leaderboard-entry-player" : "leaderboard-entry"}
                               aria-current={isPlayer ? "true" : undefined}>
                        <td className="leaderboard-entry-index"><RankCoin rank={index + 2} you={isPlayer}/></td>
                        <td className="leaderboard-entry-country">
                            <span className="leaderboard-who">
                                <CountryFlag code={line.country.code}/>
                                <FitName className="leaderboard-name" wrap>{translator().country(line.country.code)}</FitName>
                            </span>
                        </td>
                        <td className={tilesClass(delta?.net)}>
                            <TileCount tiles={line.tiles} delta={delta} short={short}/> <MapShare tiles={line.tiles} tilesCount={props.tilesCount}/>
                            {explained && line.ranks && <RankNote rank={line.ranks.tiles} on="tiles"/>}
                        </td>
                        {line.gain !== undefined && <td className="leaderboard-table-number leaderboard-table-gain">
                            <span className={gainClass(line.gain)}>{gainOf(line.gain, short)}</span>
                            {explained && line.ranks && "gain" in line.ranks && <RankNote rank={line.ranks.gain} on="gain"/>}
                        </td>}
                        {line.taken !== undefined && <td className="leaderboard-table-number leaderboard-table-gain">
                            <span>{takenOf(line.taken, short)}</span>
                            {explained && line.ranks && "taken" in line.ranks && <RankNote rank={line.ranks.taken} on="taken"/>}
                        </td>}
                        {race && <>
                            <td className="leaderboard-table-number leaderboard-table-points">{translator().number(line.points)}</td>
                            <td className="leaderboard-table-today"><Today points={line.today} battle={battle !== undefined}/></td>
                        </>}
                    </tr>
                })}
                </tbody>
            </table>
        </ScrollArea>}
    </section>
}

type LeaderFrameProps = {
    line: CountryLine
    ranks?: Ranks
    scored: boolean
    battle: boolean
    tilesCount: number
    delta?: TileDelta
    isPlayer: boolean
    anthem?: ReactNode
    hint: (figure: Figure) => HintProps
}

function LeaderFrame({line, ranks, scored, battle, tilesCount, delta, isPlayer, anthem, hint}: LeaderFrameProps) {
    const className = isPlayer ? "leader-frame prism-in leader-frame--you" : "leader-frame prism-in"
    const card = useRef<HTMLDivElement>(null)

    // The leader is the board's loudest line: the one hero card, in the prism frame.
    return <div ref={card} className="prism leader-frame-prism"><section className={className}
                    aria-label={t("board.first", {country: translator().country(line.country.code)})}
                    aria-current={isPlayer ? "true" : undefined}>
        <div className="leader-frame-row">
            <span className={isPlayer ? "coin coin-you leader-frame-coin" : "coin coin-1 leader-frame-coin"}>1</span>
            <span className="leader-frame-flag"><CountryFlag code={line.country.code}/></span>
            <span className="leader-frame-who">
                <FitName className="leader-frame-name" wrap>{translator().country(line.country.code)}</FitName>
                <span className="leader-frame-line">
                    {line.gain !== undefined && <span className="leader-frame-map">
                        <Hint {...hint("gained")}>
                            {rich("board.gainedToday", {gain: <span className={gainClass(line.gain)}>{gainOf(line.gain)}</span>})}
                        </Hint>
                    </span>}
                    {line.taken !== undefined && <span className="leader-frame-map">
                        <Hint {...hint("taken")}>
                            {rich("board.takenThisBattle", {tiles: line.taken, count: <span>{takenOf(line.taken)}</span>})}
                        </Hint>
                    </span>}
                    <span className={tilesClass(delta?.net, "leader-frame-tiles")}>
                        {scored
                            ? rich("board.leaderTilesShare", {
                                tiles: line.tiles,
                                count: <TileCount tiles={line.tiles} delta={delta}/>,
                                share: <MapShare tiles={line.tiles} tilesCount={tilesCount}/>,
                            })
                            : rich("board.leaderTiles", {tiles: line.tiles, count: <TileCount tiles={line.tiles} delta={delta}/>})}
                    </span>
                </span>
                {ranks && <span className="leader-frame-ranks">
                    {"taken" in ranks
                        ? t("board.ranksSumTaken", {tilesRank: translator().ordinal(ranks.tiles), takenRank: translator().ordinal(ranks.taken)})
                        : t("board.ranksSum", {tilesRank: translator().ordinal(ranks.tiles), gainRank: translator().ordinal(ranks.gain)})}
                </span>}
            </span>
            {scored
                ? <Hint {...hint("points")} clear={card} className="leader-frame-share">
                    {rich("board.leaderPoints", {
                        points: line.points,
                        amount: (children) => <span>{children}<Today points={line.today} battle={battle}/></span>,
                        unit: (children) => <span className="leader-frame-share-unit">{children}</span>,
                    })}
                </Hint>
                : <Hint {...hint("share")} className="leader-frame-share">
                    {rich("board.leaderShare", {
                        share: share(line.tiles, tilesCount),
                        unit: (children) => <span className="leader-frame-share-unit">{children}</span>,
                    })}
                </Hint>}
        </div>
        {anthem}
    </section></div>
}

function FitName({className, wrap, children}: {className: string, wrap?: boolean, children: string}) {
    const name = useRef<HTMLSpanElement>(null)
    useNameFit(name, wrap)
    return <span ref={name} className={className}>{children}</span>
}

type HintProps = {
    figure: Figure
    open: boolean
    guide: boolean
    onShow: (timed: boolean) => void
    onHide: () => void
    onLost: () => void
}

type Sort = {on: boolean, pick: () => void}

// The guide's bubble is wide, so it is short, and stands above the box it must not hide. The bubble centres itself on the
// width it is given: never more than the screen leaves.
const GUIDE_WIDTH_PX = 360
const SCREEN_EDGES_PX = 16
const BUBBLE_GAP_PX = 10

type HintOwnProps = {sort?: Sort, clear?: RefObject<HTMLElement | null>, className?: string, children: ReactNode}

function Hint({figure, open, guide, onShow, onHide, onLost, sort, clear, className, children}: HintProps & HintOwnProps) {
    const anchor = useRef<HTMLButtonElement>(null)
    const [gap, setGap] = useState<number>()
    const clearing = open && guide && clear !== undefined

    useLayoutEffect(() => {
        const box = clear?.current
        if (!clearing || !box || !anchor.current) return setGap(undefined)
        setGap(BUBBLE_GAP_PX + anchor.current.getBoundingClientRect().top - box.getBoundingClientRect().top)
    }, [clearing, clear])

    // A bubble opened as its sheet slides in is placed again where the sheet stops.
    const [moves, setMoves] = useState(0)
    useEffect(() => {
        if (!open) return
        const moved = (event: Event) => {
            if (event.target instanceof Node && event.target.contains(anchor.current)) setMoves((n) => n + 1)
        }
        document.addEventListener("animationend", moved, true)
        document.addEventListener("transitionend", moved, true)
        return () => {
            document.removeEventListener("animationend", moved, true)
            document.removeEventListener("transitionend", moved, true)
        }
    }, [open])

    const pointer = useRef("")
    // Open as the press began: the press put it away, so its click must not bring it back.
    const wasOpen = useRef(false)
    const described = useId()
    const mouse = (event: PointerEvent) => event.pointerType === "mouse"

    return <>
        <button type="button"
                ref={anchor}
                className={["leaderboard-hint", sort && "leaderboard-sortable", className].filter(Boolean).join(" ")}
                aria-describedby={described}
                onPointerEnter={(event) => mouse(event) && onShow(false)}
                onPointerLeave={(event) => mouse(event) && onHide()}
                onPointerDown={(event) => {
                    pointer.current = event.pointerType
                    wasOpen.current = open && event.pointerType !== "mouse"
                }}
                onClick={() => {
                    sort?.pick()
                    if (pointer.current !== "mouse" && !wasOpen.current) onShow(true)
                    pointer.current = ""
                    wasOpen.current = false
                }}>
            {sort && <span className={sort.on ? "leaderboard-sort leaderboard-sort-on" : "leaderboard-sort"} aria-hidden="true">
                <ChevronIcon size={9}/>
            </span>}
            {children}
            <span id={described} hidden>{t(FIGURES[figure])}</span>
        </button>
        {open && <Bubble key={moves} anchor={anchor} gap={gap} width={clearing ? Math.min(GUIDE_WIDTH_PX, window.innerWidth - SCREEN_EDGES_PX) : undefined} onLost={onLost}>
            {t(FIGURES[figure])}
        </Bubble>}
    </>
}

function Today({points, battle}: {points: number, battle: boolean}) {
    if (points <= 0) return null
    return <span className="leaderboard-today">
        {rich(battle ? "board.battlePoints" : "board.todayPoints", {points, hidden: (children) => <span className="sr-only">{children}</span>})}
    </span>
}

type RankedOn = "tiles" | "gain" | "taken"

const RANK_NOTES: Record<RankedOn, Key> = {
    tiles: "board.rankOnTiles",
    gain: "board.rankOnGained",
    taken: "board.rankOnTaken",
}

function RankNote({rank, on}: {rank: number, on: RankedOn}) {
    return <span className="leaderboard-rank-note">
        {rich(RANK_NOTES[on], {rank: translator().ordinal(rank), hidden: (children) => <span className="sr-only">{children}</span>})}
    </span>
}

// From these, a phone's table writes a count short: "129K", "+94K".
const SHORT_TILES = 100_000
const SHORT_GAIN = 10_000
const SHORT: Intl.NumberFormatOptions = {notation: "compact", maximumFractionDigits: 0}

function TileCount({tiles, delta, short = false}: {tiles: number, delta?: TileDelta, short?: boolean}) {
    return <span className="leaderboard-count">
        {delta && <span key={delta.beat}
                        className="leaderboard-delta"
                        style={{animationDuration: `${DELTA_HOLD_MS}ms`}}
                        aria-hidden="true"><TrendIcon down={delta.net < 0}/></span>}
        {short && tiles >= SHORT_TILES ? translator().number(tiles, SHORT) : translator().number(tiles)}
    </span>
}

function MapShare({tiles, tilesCount}: {tiles: number, tilesCount: number}) {
    return <span className="leaderboard-map-share">{t("board.mapShare", {share: sharePercent(tiles, tilesCount)})}</span>
}

const SHARE_DIGITS: Intl.NumberFormatOptions = {minimumFractionDigits: 2, maximumFractionDigits: 2}

function share(tiles: number, tilesCount: number): string {
    const percent = tiles / tilesCount * 100
    if (percent > 0 && Math.round(percent * 100) === 0) return `<${translator().number(0.01, SHARE_DIGITS)}`
    return translator().number(percent, SHARE_DIGITS)
}

function gainOf(gain: number, short = false): string {
    if (short && Math.abs(gain) >= SHORT_GAIN) return translator().number(gain, {...SHORT, signDisplay: "exceptZero"})
    return translator().number(gain, {signDisplay: "exceptZero"})
}

function takenOf(taken: number, short = false): string {
    if (short && taken >= SHORT_GAIN) return translator().number(taken, SHORT)
    return translator().number(taken)
}

function gainClass(gain: number): string | undefined {
    if (gain === 0) return undefined
    return gain > 0 ? "leaderboard-gain-up" : "leaderboard-gain-down"
}

function tilesClass(net: number | undefined, base = "leaderboard-table-number leaderboard-table-tiles"): string {
    if (net === undefined) return base
    return `${base} ${net > 0 ? "leaderboard-tiles-up" : "leaderboard-tiles-down"}`
}
