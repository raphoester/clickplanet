import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {createPortal} from "react-dom"
import {FlagMission} from "../../backends/missions.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import {t, translator} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import CountryFlag from "../components/CountryFlag.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import {partsOf} from "./orderParts.tsx"
import "../titles/TitleUnlocked.css"
import "./FlagMissionDone.css"

export type FlagMissionDoneProps = {
    mission: FlagMission
    country: string
    play: PlaySound
    onClose: () => void
}

export default function FlagMissionDone({mission, country, play, onClose}: FlagMissionDoneProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const nameId = useId()
    const [ready, setReady] = useState(false)

    useEffect(() => {
        play("title")
        const timer = setTimeout(() => setReady(true), TITLE_REVEAL.ready * 1000)
        return () => clearTimeout(timer)
    }, [play])

    useModalDialog(dialog, () => {
        if (ready) onClose()
    })

    const timing = {"--impact": `${TITLE_REVEAL.impact * 1000}ms`} as CSSProperties

    return createPortal(
        <div ref={dialog}
             className="title-reveal flag-mission-done"
             role="dialog"
             aria-modal="true"
             aria-labelledby={`${headId} ${nameId}`}
             tabIndex={-1}
             style={timing}>
            <div className="title-reveal-stage">
                <h2 id={headId} className="title-reveal-head flag-mission-done-head">{t("mission.flagDone.congratulations")}</h2>
                <div className="flag-mission-done-flag">
                    <div className="title-reveal-rays flag-mission-done-rays" aria-hidden="true"/>
                    <span className="flag-mission-done-art"><CountryFlag code={country}/></span>
                </div>
                <p id={nameId} className="flag-mission-done-country">{translator().country(country)}</p>
                <p className="flag-mission-done-points">{t("mission.flagDone.points", {points: mission.points})}</p>
                <p className="title-reveal-rank">{rich("mission.flagDone.order", {order: partsOf(mission.order).line})}</p>
                <div className="title-reveal-actions flag-mission-done-actions">
                    {ready && <button type="button" className="button button-action" onClick={onClose}>{t("common.close")}</button>}
                </div>
            </div>
            <div className="title-reveal-flash" aria-hidden="true"/>
        </div>,
        document.body,
    )
}
