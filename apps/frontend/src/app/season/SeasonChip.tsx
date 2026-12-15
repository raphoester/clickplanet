import {Trophy} from "./SeasonFacts.tsx"
import {useId, useState} from "react"
import {Season} from "../../backends/season.ts"
import {BattleToCome} from "../../backends/turn.ts"
import {Finale, finaleNear} from "../../domain/battle.ts"
import {Champion} from "../../domain/champion.ts"
import {countdownsOf, SeasonCountdown} from "../../domain/seasonClock.ts"
import {t, translator} from "../../i18n/page.ts"
import {BattleRulesButton, NextBattleDetails} from "../battle/NextBattle.tsx"
import {SupporterPin} from "../cosmetics/art"
import {useDiscoverable} from "../cosmetics/discover.ts"
import ItemLink from "../cosmetics/ItemLink.tsx"
import CountryFlag from "../components/CountryFlag.tsx"
import {ChevronIcon, ClockIcon} from "@clickplanet/ui/icons.tsx"
import {useEdge} from "../components/useEdge.ts"
import {useEscape} from "@clickplanet/ui/useDialog.ts"
import {STATUS_BOTTOM} from "../hud/StatusBar.tsx"
import {useScreen} from "../hud/screenStore.ts"
import {COUNTDOWN_WORDS} from "./countdownWords.ts"
import {FinaleDetails} from "./FinaleFacts.tsx"
import SeasonFacts from "./SeasonFacts.tsx"
import {championNames, winsLine} from "./seasonLines.ts"
import {useNow} from "./useNow.ts"
import {useRotation} from "./useRotation.ts"
import "../battle/War.css"
import "./Season.css"

export type SeasonChipProps = {
    season: Season
    nextBattle?: BattleToCome
    finale?: Finale
    dayEndsAt?: number
    compact: boolean
}

export default function SeasonChip({season, nextBattle, finale, dayEndsAt, compact}: SeasonChipProps) {
    const [chip, setChip] = useState<HTMLElement | null>(null)
    useEdge(compact ? null : chip, STATUS_BOTTOM, "bottom")
    const open = useScreen((screen) => compact ? screen.sheet === "season" : screen.popovers.season)
    const toggleSheet = useScreen((screen) => screen.toggleSheet)
    const togglePopover = useScreen((screen) => screen.togglePopover)
    const closePopover = useScreen((screen) => screen.closePopover)
    const toggle = () => compact ? toggleSheet("season") : togglePopover("season")

    const now = useNow()
    const countdowns = countdownsOf(season, now, nextBattle, dayEndsAt)
    const {shown, holds} = useRotation(countdowns.length)

    if (countdowns.length === 0) return null

    const name = translator().list(countdowns.map(lineOf))
    const near = finaleNear(finale, now) ? " season-chip--final" : ""
    const className = `season-chip ${compact ? "season-chip--compact" : "panel"}${near}${near && !compact ? " war-tape" : ""}`

    if (compact) {
        return <button type="button"
                       className={`panel-box ${className}`}
                       aria-label={name}
                       aria-expanded={open}
                       onClick={toggle}
                       {...holds}>
            <ClockIcon/>
            <Faces countdowns={countdowns} shown={shown} compact/>
        </button>
    }

    return <section ref={setChip}
                    className={className}
                    aria-label={t("season.name", {season: season.number})}
                    {...holds}>
        <button type="button"
                className="season-chip-head"
                aria-label={name}
                aria-expanded={open}
                onClick={toggle}>
            <ClockIcon/>
            <Faces countdowns={countdowns} shown={shown} compact={false}/>
            <span className="season-chip-chevron"><ChevronIcon size={16}/></span>
        </button>
        {open && <SeasonPopover season={season} nextBattle={nextBattle} finale={finale}
                                onClose={() => closePopover("season")}/>}
    </section>
}

export function ChampionChip({champion, compact}: {champion: Champion, compact: boolean}) {
    const [chip, setChip] = useState<HTMLElement | null>(null)
    useEdge(compact ? null : chip, STATUS_BOTTOM, "bottom")

    const flags = champion.countryCodes.map((code) => <CountryFlag key={code} code={code}/>)

    if (compact) {
        return <section className="panel-box season-chip season-chip--compact season-chip--champion" aria-label={winsLine(champion)}>
            <Trophy className="season-art season-chip-trophy"/>
            <span className="season-chip-left" aria-hidden="true">{flags}</span>
        </section>
    }

    return <section ref={setChip} className="panel season-chip season-chip--champion" aria-label={winsLine(champion)}>
        <div className="season-chip-head" aria-hidden="true">
            <Trophy className="season-art season-chip-trophy"/>
            <span className="season-chip-label">{t("season.championOf", {season: champion.season})}</span>
            <span className="season-chip-left">{flags}<span className="season-chip-name">{championNames(champion)}</span></span>
        </div>
    </section>
}

function Faces({countdowns, shown, compact}: {countdowns: SeasonCountdown[], shown: number, compact: boolean}) {
    const tagged = compact && countdowns.length > 1

    return <span className="season-chip-faces" aria-hidden="true">
        {countdowns.map((countdown, i) => <span key={countdown.kind}
                                                className={faceClassOf(countdown, i === shown)}>
            {compact
                ? tagged && <span className="season-chip-tag">{t(COUNTDOWN_WORDS[countdown.kind].tag)}</span>
                : <span className="season-chip-label">{t(COUNTDOWN_WORDS[countdown.kind].label)}</span>}
            <span className="season-chip-left">{translator().countdown(countdown.countdown, compact ? 2 : undefined)}</span>
        </span>)}
    </span>
}

function faceClassOf(countdown: SeasonCountdown, shown: boolean): string {
    const final = countdown.kind === "final" ? " season-chip-face--final" : ""
    return `season-chip-face${final}${shown ? "" : " season-chip-face--away"}`
}

function SeasonPopover({season, nextBattle, finale, onClose}: SeasonDetailsProps & {onClose: () => void}) {
    useEscape(onClose)
    return <div className="season-chip-body">
        {nextBattle && !nextBattle.endsSeason && <NextBattleDetails battle={nextBattle}/>}
        {finale && !finale.live && <FinaleDetails finale={finale}><FinaleRules nextBattle={nextBattle}/></FinaleDetails>}
        <SeasonFacts/>
        <SeasonPin season={season} onClose={onClose}/>
    </div>
}

// The Final Battle's rules, once it is the next battle: its teaser's cards are its rule set's, as any battle's.
function FinaleRules({nextBattle}: {nextBattle?: BattleToCome}) {
    return nextBattle?.endsSeason ? <BattleRulesButton battle={nextBattle}/> : null
}

export type SeasonDetailsProps = {
    season: Season
    nextBattle?: BattleToCome
    finale?: Finale
    dayEndsAt?: number
}

export function SeasonDetails({season, nextBattle, finale, dayEndsAt}: SeasonDetailsProps) {
    const closeSheet = useScreen((screen) => screen.closeSheet)
    const countdowns = countdownsOf(season, useNow(), nextBattle, dayEndsAt)
    if (countdowns.length === 0) return null

    return <>
        <div className="panel-box season-details-countdowns">
            {countdowns.map((countdown) => <DetailsCountdown key={countdown.kind} countdown={countdown}/>)}
        </div>
        {nextBattle && !nextBattle.endsSeason && <div className="panel-box season-details-facts season-details-battle war-tape">
            <NextBattleDetails battle={nextBattle}/>
        </div>}
        {finale && !finale.live && <div className="panel-box season-details-facts season-details-battle war-tape">
            <FinaleDetails finale={finale}><FinaleRules nextBattle={nextBattle}/></FinaleDetails>
        </div>}
        <div className="panel-box season-details-facts">
            <SeasonFacts/>
            <SeasonPin season={season} onClose={closeSheet}/>
        </div>
    </>
}

// Supporter items can use a season number or the schedule's season-N identifier.
function SeasonPin({season, onClose}: {season: Season, onClose: () => void}) {
    const numbered = `badge.${season.number}`
    const byNumber = useDiscoverable(numbered)
    const byBook = season.bookId === `season-${season.number}`
    if (!byNumber && !byBook) return null

    return <ItemLink itemId={byNumber ? numbered : `badge.${season.bookId}`} entry="season" onClose={onClose}>
        <SupporterPin season={String(season.number)}/>
    </ItemLink>
}

function DetailsCountdown({countdown}: {countdown: SeasonCountdown}) {
    const label = useId()

    return <div className={countdown.kind === "final" ? "season-details-countdown season-chip-face--final" : "season-details-countdown"}>
        <span id={label} className="menu-label">{t(COUNTDOWN_WORDS[countdown.kind].label)}</span>
        <span className="season-chip-left" role="timer" aria-labelledby={label}>{translator().countdown(countdown.countdown)}</span>
    </div>
}

function lineOf(countdown: SeasonCountdown): string {
    return t(COUNTDOWN_WORDS[countdown.kind].line, {time: translator().countdown(countdown.countdown)})
}
