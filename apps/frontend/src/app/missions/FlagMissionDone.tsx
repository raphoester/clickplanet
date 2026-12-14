import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {FlagMission} from "../../backends/missions.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import {t, translator} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import CountryFlag from "../components/CountryFlag.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import Moment from "../moment/Moment.tsx"
import {partsOf} from "./orderParts.tsx"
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

    // The mission paid season points: its Close takes them, gold.
    return <Moment dialog={dialog}
                   headId={headId}
                   head={t("mission.flagDone.congratulations")}
                   labelledBy={`${headId} ${nameId}`}
                   className="flag-mission-done"
                   style={timing}
                   actions={ready && <button type="button" className="button button-gold" onClick={onClose}>{t("common.close")}</button>}
                   over={<div className="moment-flash" aria-hidden="true"/>}>
        <div className="flag-mission-done-flag">
            <div className="moment-rays flag-mission-done-rays" aria-hidden="true"/>
            <span className="flag-mission-done-art"><CountryFlag code={country}/></span>
        </div>
        <p id={nameId} className="moment-name">{translator().country(country)}</p>
        <p className="flag-mission-done-points">{t("mission.flagDone.points", {points: mission.points})}</p>
        <p className="moment-line">{rich("mission.flagDone.order", {order: partsOf(mission.order).line})}</p>
    </Moment>
}
