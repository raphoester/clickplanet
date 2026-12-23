import {XpSource} from "../../backends/progression.ts"
import {isClickGain, XpPop} from "../../domain/xpPops.ts"
import {t, translator} from "../../i18n/page.ts"
import {Key} from "../../i18n/translator.ts"
import "./Level.css"

const WHY: Record<XpSource, Key> = {
    tilesTaken: "level.why.tilesTaken",
    voidStrikes: "level.why.voidStrikes",
    daysPlayed: "level.why.daysPlayed",
    missionsDone: "level.why.missionsDone",
    bombsDropped: "level.why.bombsDropped",
    boxesCaught: "level.why.boxesCaught",
    rightAnswers: "level.why.rightAnswers",
    tilesFortified: "level.why.tilesFortified",
}

// The amount bumps at each gain. Skip screen reader announcements for gains that come with every click.
export default function XpGainPop({pop}: {pop: XpPop}) {
    const amount = t("level.gained", {xp: translator().number(pop.xp)})
    const why = t(WHY[pop.source])
    return <span className="xp-gain">
        <span key={pop.bumps} className="xp-gain-amount">{amount}</span>
        <span className="xp-gain-why">{why}</span>
        {!isClickGain(pop.source) && <span className="sr-only" role="status">{`${amount} ${why}`}</span>}
    </span>
}
