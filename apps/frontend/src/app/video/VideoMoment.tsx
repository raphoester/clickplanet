import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {createPortal} from "react-dom"
import {VideoStory} from "../../domain/video/story.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import {FilmIcon} from "@clickplanet/ui/icons.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {countryInOf} from "../missions/orderParts.tsx"
import {PlaySound} from "../sound/soundPlayer.ts"
import {t} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import "../titles/TitleUnlocked.css"
import "../clips/ClipNotice.css"
import "./VideoMoment.css"

export type VideoMomentProps = {
    story: VideoStory
    play: PlaySound
    onMake: () => void
    onClose: () => void
}

// The flag is losing a country: the moment says so, and offers the video that calls for help. Not the video's
// headline: shown alone, out of the video, it read as news nobody explained.
export default function VideoMoment({story, play, onMake, onClose}: VideoMomentProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const lineId = useId()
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
             className="title-reveal clip-notice video-moment"
             role="dialog"
             aria-modal="true"
             aria-labelledby={`${headId} ${lineId}`}
             tabIndex={-1}
             style={timing}>
            <div className="title-reveal-stage">
                <h2 id={headId} className="title-reveal-head clip-notice-head">{t("video.moment.head")}</h2>
                <div className="title-reveal-medal">
                    <div className="title-reveal-rays" aria-hidden="true"/>
                    <span className="title-reveal-float video-moment-flag"><CountryFlag code={story.flag}/></span>
                </div>
                <p id={lineId} className="title-reveal-name video-moment-line">
                    {rich("video.moment.losing", {where: countryInOf(story.country)})}
                </p>
                <p className="title-reveal-rank video-moment-why">{t("video.moment.why")}</p>
                <div className="title-reveal-actions clip-notice-actions">
                    {ready && <>
                        <button type="button" className="button button-action" onClick={() => {
                            onClose()
                            onMake()
                        }}>
                            <FilmIcon size={22}/>
                            {t("video.make")}
                        </button>
                        <button type="button" className="button button-secondary" onClick={onClose}>{t("video.moment.later")}</button>
                    </>}
                </div>
            </div>
            <div className="title-reveal-flash" aria-hidden="true"/>
        </div>,
        document.body,
    )
}
