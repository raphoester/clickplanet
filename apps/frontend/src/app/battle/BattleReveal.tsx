import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {createPortal} from "react-dom"
import {Battle} from "../../domain/battle.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import {t} from "../../i18n/page.ts"
import SwordsArt from "../components/SwordsArt.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import {battleEndsLine} from "./battleLines.ts"
import "../titles/TitleUnlocked.css"
import "../season/Moment.css"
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

    return createPortal(
        <div ref={dialog}
             className="title-reveal moment battle-reveal"
             role="dialog"
             aria-modal="true"
             aria-labelledby={headId}
             tabIndex={-1}
             style={timing}>
            <div className="moment-burst" aria-hidden="true"/>
            <div className="title-reveal-stage">
                <h2 id={headId} className="title-reveal-head moment-title">{t(battle.endsSeason ? "finale.started" : "battle.started")}</h2>
                <div className="title-reveal-medal">
                    <div className="title-reveal-rays" aria-hidden="true"/>
                    <div className="title-reveal-wave" aria-hidden="true"/>
                    <span className="title-reveal-float">
                        <span className="battle-reveal-disc" aria-hidden="true"><SwordsArt/></span>
                    </span>
                </div>
                {battle.description && <p className="title-reveal-rank battle-reveal-text" dir="auto">{battle.description}</p>}
                <p className="title-reveal-rank">{battleEndsLine(battle, openedAt)}</p>
                <div className="title-reveal-actions">
                    {ready && <button type="button" className="button button-action button-hero" onClick={onClose}>{t("battle.toTheGlobe")}</button>}
                </div>
            </div>
            <div className="title-reveal-flash" aria-hidden="true"/>
        </div>,
        document.body,
    )
}
