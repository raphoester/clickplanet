import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {createPortal} from "react-dom"
import {Reaction} from "../../gen/grpc/chat/v1/chat_pb.ts"
import {BROKEN_REVEAL, FREEZE_REVEAL, STREAK_REVEAL, StreakMoment as Moment} from "../../domain/streakMoment.ts"
import {t, translator} from "../../i18n/page.ts"
import {Key} from "../../i18n/translator.ts"
import {REACTION_IMAGES} from "../chat/reactionsAsset.ts"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import FreezeIcon from "./FreezeIcon.tsx"
import "../titles/TitleUnlocked.css"
import "./StreakMoment.css"

const FIRE = REACTION_IMAGES.get(Reaction.FIRE)?.url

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

    return createPortal(
        <div ref={dialog}
             className={`title-reveal streak-moment streak-moment--${moment.kind}`}
             role="dialog"
             aria-modal="true"
             aria-labelledby={`${headId} ${daysId}`}
             tabIndex={-1}
             style={timing}>
            <div className="title-reveal-stage">
                <h2 id={headId} className="title-reveal-head streak-moment-head">{t(HEAD[moment.kind])}</h2>
                <div className="streak-moment-art" aria-hidden="true">
                    {!broken && <div className="title-reveal-rays streak-moment-rays"/>}
                    {FIRE && <span className="streak-moment-fire" style={{"--fire": `url("${FIRE}")`} as CSSProperties}>
                        <img src={FIRE} alt="" draggable={false}/>
                    </span>}
                    {moment.kind === "frozen" && <span className="streak-moment-ice">
                        <FreezeIcon/>
                        {moment.freezesUsed > 1 && <span className="streak-moment-ice-count">
                            ×{translator().number(moment.freezesUsed)}
                        </span>}
                    </span>}
                    <span className="streak-moment-count">
                        <span className="streak-moment-from">{translator().number(moment.from)}</span>
                        {!broken && <span className="streak-moment-to">{translator().number(moment.to)}</span>}
                    </span>
                </div>
                <p id={daysId} className="streak-moment-days">
                    {broken ? t("streak.moment.best", {days: moment.best}) : t("streak.moment.days", {days: moment.to})}
                </p>
                {held !== undefined && held > 0 && <FreezesLeft held={held}/>}
                <div className="title-reveal-actions streak-moment-actions">
                    {ready && <button type="button" className="button button-action" onClick={onClose}>{t("common.ok")}</button>}
                </div>
            </div>
        </div>,
        document.body,
    )
}

// The freezes the account still holds, as ice cubes beside their number.
function FreezesLeft({held}: {held: number}) {
    return <p className="streak-moment-freezes" aria-label={t("streak.freezes.left", {count: held})}>
        {Array.from({length: Math.min(held, MOST_CUBES)}, (_, i) => <FreezeIcon key={i} size={28}/>)}
        <span aria-hidden="true">{translator().number(held)}</span>
    </p>
}
