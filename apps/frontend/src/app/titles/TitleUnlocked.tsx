import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {PlayerTitle} from "../../backends/progression.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import Moment from "../moment/Moment.tsx"
import MomentMedal from "../moment/MomentMedal.tsx"
import TitleEmblem from "./TitleEmblem.tsx"
import {METALS, metalOf, rankLine, ribbonOf} from "./titleArt.ts"
import {t} from "../../i18n/page.ts"
import "./Titles.css"
import "./TitleUnlocked.css"

export type TitleUnlockedProps = {
    title: PlayerTitle
    play: PlaySound
    onWear: (id: string) => Promise<unknown>
    onClose: () => void
}

export default function TitleUnlocked({title, play, onWear, onClose}: TitleUnlockedProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const nameId = useId()
    const [sparks] = useState(() => ["var(--gold)", "var(--gold-light)", "var(--cream)", METALS[metalOf(title)], ribbonOf(title)])
    const [ready, setReady] = useState(false)
    const [wearing, setWearing] = useState(false)
    const line = rankLine(title)

    useEffect(() => {
        play("title")
        const timer = setTimeout(() => setReady(true), TITLE_REVEAL.ready * 1000)
        return () => clearTimeout(timer)
    }, [play])

    useModalDialog(dialog, () => {
        if (ready) onClose()
    })

    const wear = () => {
        setWearing(true)
        onWear(title.id).then(onClose, (e) => {
            console.error("Could not wear the title", e)
            setWearing(false)
        })
    }

    const timing = {"--impact": `${TITLE_REVEAL.impact * 1000}ms`, "--metal": METALS[metalOf(title)]} as CSSProperties

    return <Moment dialog={dialog}
                   headId={headId}
                   head={t("title.newTitle")}
                   labelledBy={`${headId} ${nameId}`}
                   className="title-unlocked"
                   style={timing}
                   actions={ready && <>
                       <button type="button" className="button button-secondary" onClick={onClose}>{t("common.close")}</button>
                       <button type="button" className="button button-gold title-wear-button" disabled={wearing} onClick={wear}>
                           {t("title.wear")}
                       </button>
                   </>}
                   over={<div className="moment-flash" aria-hidden="true"/>}>
        <MomentMedal sparks={sparks}><TitleEmblem title={title} size={200} ribbon/></MomentMedal>
        <p id={nameId} className="moment-name title-unlocked-name">{title.name}</p>
        {line && <p className="moment-line">{line}</p>}
    </Moment>
}
