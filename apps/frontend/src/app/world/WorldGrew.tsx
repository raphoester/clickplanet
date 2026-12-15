import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import type {WorldGrew as Grown} from "../../domain/worldGrew.ts"
import {t} from "../../i18n/page.ts"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import Moment from "../moment/Moment.tsx"
import {PlaySound} from "../sound/soundPlayer.ts"
import "./WorldGrew.css"

export type WorldGrewProps = {
    grew: Grown
    play: PlaySound
    onClose: () => void
}

// The world's switch of board, once per browser: the title reveal's stage, the globe in place of a title.
export default function WorldGrew({grew, play, onClose}: WorldGrewProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const timesId = useId()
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

    return <Moment dialog={dialog}
                   headId={headId}
                   head={t("world.grew.head")}
                   labelledBy={`${headId} ${timesId}`}
                   className="world-grew"
                   style={timing}
                   actions={ready && <button type="button" className="button button-action" onClick={onClose}>{t("common.close")}</button>}
                   over={<div className="moment-flash" aria-hidden="true"/>}>
        <div className="world-grew-globe">
            <div className="moment-rays world-grew-rays" aria-hidden="true"/>
            <img className="world-grew-art" src="/static/logo-planet.svg" alt="" width={150} height={150}/>
        </div>
        <p id={timesId} className="moment-name world-grew-times">{t("world.grew.times", {times: grew.times})}</p>
        <p className="moment-line">{t("world.grew.kept")}</p>
    </Moment>
}
