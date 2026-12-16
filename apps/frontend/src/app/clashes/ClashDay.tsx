import type {Allowance, ClashRules} from "../../backends/clashes.ts"
import {timeLeftTo} from "../../domain/seasonClock.ts"
import {t, translator} from "../../i18n/page.ts"
import type {Key} from "../../i18n/translator.ts"
import {useNow} from "../season/useNow.ts"
import {leftToday} from "./dayLeft.ts"

// The game day ends at 21:00 UTC, not at the player's midnight.
export function DayEnd({at, line = "clashes.moreIn"}: {at: number, line?: Key}) {
    const now = useNow()
    return at > now ? <>{t(line, {time: translator().countdown(timeLeftTo(at, now))})}</> : null
}

export function ClashDay({rules, allowance}: {rules: ClashRules, allowance: Allowance}) {
    const left = leftToday(rules, allowance)
    const count = (key: Key, n: number, free: number) =>
        <span className={n === 0 ? "clashes-day-count clashes-day-count--out" : "clashes-day-count"}>
            {t(key, {left: translator().number(n), free: translator().number(free)})}
        </span>
    return <p className="clashes-day" role="status">
        {count("clashes.opensCount", left.opens, rules.freeOrganised)}
        {count("clashes.joinsCount", left.joins, rules.freeJoined)}
        <span className="clashes-day-reset"><DayEnd at={allowance.dayEndsAt} line="clashes.resetsIn"/></span>
    </p>
}

export function RegionRule({rules, level}: {rules: ClashRules, level?: number}) {
    return <>
        {(level ?? 0) < rules.organiserLevel && <p className="clash-hint">{t("clashes.levelRule", {level: translator().number(rules.organiserLevel)})}</p>}
        <p className="clash-hint">{t("clashes.regionRule", {tiles: translator().number(rules.leastRegionTiles), share: translator().number(rules.regionSharePercent)})}</p>
    </>
}
