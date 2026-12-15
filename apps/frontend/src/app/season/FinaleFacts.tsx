import {ReactNode} from "react"
import {Finale, finaleMinutes} from "../../domain/battle.ts"
import {t, translator} from "../../i18n/page.ts"
import Art from "../art/Art.tsx"
import "../battle/War.css"
import {dayAndTimeRange} from "./dates.ts"
import {Fact} from "./SeasonFacts.tsx"

// The season's Final Battle, from the schedule: when, how long, what it is worth, and the operator's words. `children`
// go under them: its rules, once it is the next battle.
export function FinaleDetails({finale, children}: {finale: Finale, children?: ReactNode}) {
    return <div className="finale-details">
        <p className="finale-details-head">
            <Art name="battle" size={44}/>
            <span className="finale-details-name">{t("finale.title")}</span>
        </p>
        <p className="finale-details-when">{dayAndTimeRange(finale.startsAt, finale.endsAt)}</p>
        <FinaleFacts finale={finale}/>
        {children}
    </div>
}

export function FinaleFacts({finale}: {finale: Finale}) {
    return <>
        {finale.description && <p className="finale-details-words" dir="auto">{finale.description}</p>}
        <ul className="season-facts">
            <Fact art="hourglass"
                  name={t("finale.lengthOfWar", {length: translator().length(finaleMinutes(finale))})}
                  text={t("finale.lengthRule")}/>
            {finale.times > 1 && <Fact art="swords"
                                       name={t("battle.pointsTimes", {times: finale.times})}
                                       text={t("finale.timesRule", {times: finale.times})}/>}
            <Fact art="trophy" name={t("finale.lastWord")} text={t("finale.lastWordRule")}/>
        </ul>
    </>
}
