import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {BROKEN_REVEAL, FREEZE_REVEAL, STREAK_REVEAL, StreakMoment as Moment} from "../../domain/streakMoment.ts"
import {t, translator} from "../../i18n/page.ts"
import {Key} from "../../i18n/translator.ts"
import Art from "../art/Art.tsx"
import {PICTURES} from "../art/pictures.ts"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import MomentFrame from "../moment/Moment.tsx"
import FreezeIcon from "./FreezeIcon.tsx"
import {useRepair} from "../wallet/walletStore.ts"
import {RepairButton} from "./RepairOffer.tsx"
import "./StreakMoment.css"

const HEAD: Record<Moment["kind"], Key> = {
    extended: "streak.moment.extended",
    frozen: "streak.moment.frozen",
    broken: "streak.moment.broken",
}

// When the count turns, and when OK shows.
const REVEAL: Record<Moment["kind"], {impact: number, ready: number}> = {
    extended: STREAK_REVEAL,
    frozen: FREEZE_REVEAL,
    broken: {impact: 0, ready: BROKEN_REVEAL.ready},
}

// The most ice cubes drawn for the freezes left; past it, the number says the rest.
const MOST_CUBES = 3

export type StreakMomentProps = {
    moment: Moment
    play: PlaySound
    onClose: () => void
}

// The streak the page last showed turning into the streak read, under the flame: a freeze breaking on it first when one
// kept a missed day, or the flame gone grey when the streak broke. Nothing closes it before the count has turned.
export default function StreakMoment({moment, play, onClose}: StreakMomentProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const daysId = useId()
    const [ready, setReady] = useState(false)
    const reveal = REVEAL[moment.kind]
    const broken = moment.kind === "broken"
    const offer = useRepair(broken, moment.accountId)
    const repair = broken ? offer : undefined

    useEffect(() => {
        if (!broken) play("title")
        const timer = setTimeout(() => setReady(true), reveal.ready * 1000)
        return () => clearTimeout(timer)
    }, [play, broken, reveal.ready])

    useModalDialog(dialog, () => {
        if (ready) onClose()
    })

    const timing = {"--impact": `${reveal.impact * 1000}ms`} as CSSProperties
    const held = moment.kind === "extended" ? undefined : moment.freezesHeld

    return <MomentFrame dialog={dialog}
                   headId={headId}
                   head={t(repair ? "streak.repair.title" : HEAD[moment.kind])}
                   labelledBy={`${headId} ${daysId}`}
                   mood={broken ? "quiet" : "default"}
                   className={`streak-moment streak-moment--${moment.kind}${repair ? " streak-moment--repairable" : ""}`}
                   style={timing}
                   stacked={!!repair}
                   actions={ready && (repair ? <>
                       <RepairButton repair={repair} onOpen={onClose}/>
                       <button type="button" className="button button-secondary" onClick={onClose}>{t("streak.repair.skip")}</button>
                   </> : <button type="button" className="button button-action" onClick={onClose}>{t("common.ok")}</button>)}>
        <div className="streak-moment-art" aria-hidden="true">
            {!broken && <div className="moment-rays streak-moment-rays"/>}
            <span className="streak-moment-fire" style={{"--fire": `url("${PICTURES.flame}")`} as CSSProperties}>
                <Art name="flame"/>
            </span>
            {moment.kind === "frozen" && <span className="streak-moment-ice">
                <FreezeIcon/>
                {moment.freezesUsed > 1 && <span className="streak-moment-ice-count">
                    ×{translator().number(moment.freezesUsed)}
                </span>}
            </span>}
            <span className="streak-moment-count">
                <span className="streak-moment-from">{translator().number(repair?.days ?? moment.from)}</span>
                {!broken && <span className="streak-moment-to">{translator().number(moment.to)}</span>}
            </span>
        </div>
        <p id={daysId} className="moment-name streak-moment-days">
            {broken ? t("streak.moment.best", {days: moment.best}) : t("streak.moment.days", {days: moment.to})}
        </p>
        {held !== undefined && held > 0 && <FreezesLeft held={held}/>}
    </MomentFrame>
}

// The freezes the account still holds, as ice cubes beside their number.
function FreezesLeft({held}: {held: number}) {
    return <p className="streak-moment-freezes" aria-label={t("streak.freezes.left", {count: held})}>
        {Array.from({length: Math.min(held, MOST_CUBES)}, (_, i) => <FreezeIcon key={i} size={28}/>)}
        <span aria-hidden="true">{translator().number(held)}</span>
    </p>
}
