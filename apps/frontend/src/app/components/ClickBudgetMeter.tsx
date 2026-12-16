import {ReactNode, useRef, useState} from 'react'
import {ClickBudget, now, rallied, secondsToOneMore} from "../../backends/clickBudget.ts"
import {ClickMeter} from "@clickplanet/ui/ClickMeter.tsx"
import {factor} from "../../domain/clickPrice.ts"
import {DiscordIcon, HourglassIcon, LockIcon, UsersIcon} from "@clickplanet/ui/icons.tsx"
import {timeLeftTo} from "../../domain/seasonClock.ts"
import {useNow} from "../season/useNow.ts"
import {useEscape} from "@clickplanet/ui/useDialog.ts"
import {offerText, SHARED_WITH} from "./clickOffer.ts"
import Bubble from "@clickplanet/ui/Bubble.tsx"
import CountryFlag from "./CountryFlag.tsx"
import RecruitButton from "../share/RecruitButton.tsx"
import {Country} from "../../domain/countries.ts"
import {ShareAddress} from "../../domain/shareCard.ts"
import {breakHeadline} from "../share/shareLines.ts"
import DiscordButton from "../alerts/DiscordButton.tsx"
import {DiscordOffer} from "../alerts/useDiscordAlerts.ts"
import {useScreen} from "../hud/screenStore.ts"
import {heldLine} from "../heldLine.ts"
import {useRefusedClicks} from "../clicks/refusedClicksStore.ts"
import {useClickBudget} from "../clicks/clickBudgetStore.ts"
import {t, translator} from "../../i18n/page.ts"
import {directionOf} from "../../i18n/languages.ts"
import {rich} from "../../i18n/rich.tsx"
import {useNarrowDock} from "../compact.ts"
import {useEdge} from "./useEdge.ts"
import DockTag from "../tags/DockTag.tsx"
import {DockTray} from "./dockTray.ts"
import "./ClickBudgetMeter.css"

export const DOCK_DRAWN_HEIGHT = "--dock-drawn-height"

export type ClickBudgetMeterProps = {
    children?: ReactNode
    // A line across the whole dock, under the clicks and what the children hold.
    footer?: ReactNode
    onSignIn?: () => void
    compact?: boolean
    popover?: ReactNode
    // The map takes no play: the dock says so, and when the next season starts when one is planned.
    frozen?: {nextSeason?: {number: number, startsAt: number}, country: Country, address: ShareAddress}
    discord?: DiscordOffer
}

const COUNTDOWN_FROM_S = 1.5

export default function ClickBudgetMeter({
    children,
    footer,
    onSignIn,
    compact = false,
    popover,
    frozen,
    discord,
}: ClickBudgetMeterProps) {
    const budget = useClickBudget((store) => store.budget)
    const refusals = useRefusedClicks((refused) => refused.refusals)
    const lockedOut = useRefusedClicks((refused) => refused.lockedOut)
    const outOfReach = useRefusedClicks((refused) => refused.outOfReach)
    const root = useRef<HTMLDivElement>(null)
    const wait = useRef<HTMLSpanElement>(null)
    const rally = useRef<HTMLSpanElement>(null)
    const narrow = useNarrowDock()
    const [dock, setDock] = useState<HTMLElement | null>(null)
    const [tray, setTray] = useState<HTMLElement | null>(null)
    useEdge(dock, DOCK_DRAWN_HEIGHT, "height")
    const open = useScreen((screen) => compact ? screen.sheet === "clicks" : screen.popovers.clicks)
    const toggleSheet = useScreen((screen) => screen.toggleSheet)
    const togglePopover = useScreen((screen) => screen.togglePopover)
    const toggleOpen = () => compact ? toggleSheet("clicks") : togglePopover("clicks")

    // What moves with the clock beside the meter: the wait for one more click, and the rally's chip until its ring ends.
    const onFrame = (at: number) => {
        if (!budget) return
        if (wait.current) {
            const text = waitText(budget, at)
            if (wait.current.textContent !== text) wait.current.textContent = text
        }
        if (rally.current) rally.current.hidden = !rallied(budget, at)
    }

    if (frozen) {
        return <div ref={setDock} className="click-budget-dock panel">
            <div ref={root} className="click-budget click-budget-frozen" role="status">
                <LockIcon/>
                <FrozenLines nextSeason={frozen.nextSeason}/>
            </div>
            <div className="click-budget-frozen-links">
                <RecruitButton address={frozen.address}
                               text={breakHeadline(frozen.country, frozen.nextSeason?.number)}
                               className="button button-mini button-secondary click-budget-invite"
                               icon={<CountryFlag code={frozen.country.code}/>}
                               label={t("play.invite")}/>
                <DiscordButton offer={discord} className="button button-mini button-discord click-budget-discord">
                    <DiscordIcon size={20}/>
                    {!compact && <span aria-hidden="true">Discord</span>}
                </DiscordButton>
            </div>
        </div>
    }

    if (!budget) return children ? <div ref={setDock} className="click-budget-dock panel">
        <DockTray.Provider value={tray}>{children}</DockTray.Provider>
        <div ref={setTray} className="click-budget-tray panel"/>
    </div> : null

    // What a click takes inside the ring: "0.5 per click", the price, never a multiplier.
    const rallyCost = budget.rally && costText(budget.rally.cost)

    const slowdown = budget.price && budget.price.slowdown > 1 ? budget.price.slowdown : undefined

    const speedUp = onSignIn && budget.linkedMultiplier

    const offer = speedUp && !compact && !slowdown

    return <div ref={setDock} className="click-budget-dock panel">
        <div className="click-budget-shell">
            <ClickMeter
                ref={root}
                budget={budget}
                continuous
                refusals={refusals}
                label={t("clicks.meter")}
                number={clicksText}
                line={(count) => rich("clicks.left", {
                    count,
                    unit: (words) => <span className="click-budget-unit">{words}</span>,
                })}
                onFrame={onFrame}
                wakeAt={budget.rally?.until}/>

            <div className="click-budget-line">
                <span ref={rally}
                      className="chip click-budget-rally"
                      role="img"
                      aria-label={rallyCost && t("clicks.ralliedLabel", {cost: rallyCost})}
                      title={rallyCost && t("clicks.ralliedLabel", {cost: rallyCost})}
                      hidden={!rallied(budget, now())}>
                    <span aria-hidden="true">{rallyCost && t("clicks.ralliedCost", {cost: rallyCost})}</span>
                </span>
                {slowdown && <span className="chip click-budget-toll"
                                   role="img"
                                   aria-label={t("clicks.refillsSlower", {factor: factor(slowdown)})}>
                    <HourglassIcon/>
                    <span aria-hidden="true">{t(compact || narrow ? "clicks.factor" : "clicks.slower", {factor: factor(slowdown)})}</span>
                </span>}
                {slow(budget) && <span ref={wait} className="click-budget-next">{waitText(budget, now())}</span>}
                {budget.sharedWith && <span className="click-budget-shared"
                                            role="img"
                                            aria-label={t(SHARED_WITH[budget.sharedWith])}
                                            title={t(SHARED_WITH[budget.sharedWith])}>
                    <UsersIcon size={15}/>
                </span>}
                {offer && <button type="button"
                                  className="button button-mini button-action click-budget-sign-in"
                                  onClick={onSignIn}>
                    <BoltIcon/>
                    <span>{offerText(budget.sharedWith, speedUp, budget.fastStart)}</span>
                </button>}
            </div>

            {popover && <button type="button"
                                className="click-budget-open"
                                aria-label={t("clicks.yours")}
                                aria-expanded={open}
                                onClick={toggleOpen}/>}
        </div>

        <DockTray.Provider value={tray}>{children}</DockTray.Provider>
        <div ref={setTray} className="click-budget-tray panel"/>

        {footer && <div className="click-budget-footer"><DockTag/>{footer}</div>}

        {lockedOut && <Bubble key={lockedOut.id} anchor={root}>{heldLine(lockedOut.allegiance, Date.now())}</Bubble>}

        {outOfReach && !lockedOut && <Bubble key={`reach-${outOfReach.id}`} anchor={root}>{t("clicks.outOfReach")}</Bubble>}

        {open && !compact && popover && <Popover onClose={toggleOpen}>{popover}</Popover>}
    </div>
}

function Popover({children, onClose}: {children: ReactNode, onClose: () => void}) {
    useEscape(onClose)
    return <div className="click-budget-popover panel">{children}</div>
}

function costText(cost: number): string {
    return translator().number(cost, {maximumFractionDigits: 2})
}

function clicksText(clicks: number): string {
    return translator().number(clicks, {minimumFractionDigits: 1, maximumFractionDigits: 1})
}

function slow(budget: ClickBudget): boolean {
    return budget.perSecond > 0 && 1 / budget.perSecond >= COUNTDOWN_FROM_S
}

function waitText(budget: ClickBudget, at: number): string {
    const left = secondsToOneMore(budget, at)
    if (left === undefined) return ""
    const text = t("clicks.nextIn", {time: translator().number(Math.ceil(left), {style: "unit", unit: "second", unitDisplay: "narrow"})})
    // The line is written by the clock as plain text, so the "+1" inside it is set left to right with isolates: right to
    // left reads it "1+" (docs/i18n.md, Right to left).
    return directionOf(translator().language) === "rtl" ? text.replace(SIGNED, "\u2066$&\u2069") : text
}

const SIGNED = /[+−-]\p{Nd}+/u

export function BoltIcon() {
    return <svg className="click-budget-sign-in-icon" width="14" height="14" viewBox="0 0 24 24" fill="currentColor"
                aria-hidden="true">
        <path d="M13 2 4 14h7l-1 8 9-12h-7z"/>
    </svg>
}

function FrozenLines({nextSeason}: {nextSeason?: {number: number, startsAt: number}}) {
    const now = useNow()
    return <span className="click-budget-frozen-lines">
        <span className="click-budget-frozen-head">{t("clicks.mapFrozen")}</span>
        {nextSeason && nextSeason.startsAt > now && <span className="click-budget-frozen-next">
            {rich("clicks.seasonStartsIn", {
                season: nextSeason.number,
                time: <span role="timer">{translator().countdown(timeLeftTo(nextSeason.startsAt, now))}</span>,
            })}
        </span>}
    </span>
}
