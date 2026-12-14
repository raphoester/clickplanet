import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {Battle} from "../../domain/battle.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import {t} from "../../i18n/page.ts"
import SwordsArt from "../components/SwordsArt.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import Moment from "../moment/Moment.tsx"
import MomentMedal from "../moment/MomentMedal.tsx"
import {PlaySound} from "../sound/soundPlayer.ts"
import {battleEndsLine} from "./battleLines.ts"
import "./Battle.css"

export type BattleRevealProps = {
    battle: Battle
    play: PlaySound
    onClose: () => void
}

export default function BattleReveal({battle, play, onClose}: BattleRevealProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const [ready, setReady] = useState(false)
    const [openedAt] = useState(Date.now)

    useEffect(() => {
        play("title")
        const timer = setTimeout(() => setReady(true), TITLE_REVEAL.ready * 1000)
        return () => clearTimeout(timer)
    }, [play])

    useModalDialog(dialog, () => {
        if (ready) onClose()
    })

    const timing = {"--impact": `${TITLE_REVEAL.impact * 1000}ms`} as CSSProperties

    return <Moment dialog={dialog}
                   headId={headId}
                   head={t(battle.endsSeason ? "finale.started" : "battle.started")}
                   labelledBy={headId}
                   mood="battle"
                   className="battle-reveal"
                   style={timing}
                   actions={ready && <button type="button" className="button button-action" onClick={onClose}>{t("battle.toTheGlobe")}</button>}
                   over={<div className="moment-flash" aria-hidden="true"/>}>
        <MomentMedal>
            <span className="battle-reveal-disc" aria-hidden="true"><SwordsArt/></span>
        </MomentMedal>
        {battle.description && <p className="moment-line battle-reveal-text" dir="auto">{battle.description}</p>}
        <p className="moment-line">{battleEndsLine(battle, openedAt)}</p>
    </Moment>
}
