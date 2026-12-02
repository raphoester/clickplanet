import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {createPortal} from "react-dom"
import {Reaction} from "../../gen/grpc/chat/v1/chat_pb.ts"
import {STREAK_REVEAL, StreakMoment as Moment} from "../../domain/streakMoment.ts"
import {t, translator} from "../../i18n/page.ts"
import {Key} from "../../i18n/translator.ts"
import {REACTION_IMAGES} from "../chat/reactionsAsset.ts"
import {useModalDialog} from "../components/useDialog.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import "../titles/TitleUnlocked.css"
import "./StreakMoment.css"

const FIRE = REACTION_IMAGES.get(Reaction.FIRE)?.url

const HEAD: Record<Moment["kind"], Key> = {
    extended: "streak.moment.extended",
}

export type StreakMomentProps = {
    moment: Moment
    play: PlaySound
    onClose: () => void
}

// The streak the page last showed turning into the streak read, under the flame. Nothing closes it before the count
// has turned.
export default function StreakMoment({moment, play, onClose}: StreakMomentProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const daysId = useId()
    const [ready, setReady] = useState(false)

    useEffect(() => {
        play("title")
        const timer = setTimeout(() => setReady(true), STREAK_REVEAL.ready * 1000)
        return () => clearTimeout(timer)
    }, [play])

    useModalDialog(dialog, () => {
        if (ready) onClose()
    })

    const timing = {"--impact": `${STREAK_REVEAL.impact * 1000}ms`} as CSSProperties

    return createPortal(
        <div ref={dialog}
             className="title-reveal streak-moment"
             role="dialog"
             aria-modal="true"
             aria-labelledby={`${headId} ${daysId}`}
             tabIndex={-1}
             style={timing}>
            <div className="title-reveal-stage">
                <h2 id={headId} className="title-reveal-head streak-moment-head">{t(HEAD[moment.kind])}</h2>
                <div className="streak-moment-art" aria-hidden="true">
                    <div className="title-reveal-rays streak-moment-rays"/>
                    {FIRE && <img className="streak-moment-fire" src={FIRE} alt="" draggable={false}/>}
                    <span className="streak-moment-count">
                        <span className="streak-moment-from">{translator().number(moment.from)}</span>
                        <span className="streak-moment-to">{translator().number(moment.to)}</span>
                    </span>
                </div>
                <p id={daysId} className="streak-moment-days">{t("streak.moment.days", {days: moment.to})}</p>
                <div className="title-reveal-actions streak-moment-actions">
                    {ready && <button type="button" className="button button-gold" onClick={onClose}>{t("common.ok")}</button>}
                </div>
            </div>
        </div>,
        document.body,
    )
}
