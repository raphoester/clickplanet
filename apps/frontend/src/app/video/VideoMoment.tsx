import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {VideoStory} from "../../domain/video/story.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import {FilmIcon} from "@clickplanet/ui/icons.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {countryInOf} from "../missions/orderParts.tsx"
import {PlaySound} from "../sound/soundPlayer.ts"
import {t} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import Moment from "../moment/Moment.tsx"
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

    return <Moment dialog={dialog}
                   headId={headId}
                   head={t("video.moment.head")}
                   labelledBy={`${headId} ${lineId}`}
                   className="video-moment"
                   style={timing}
                   // "Make my video" with its icon does not fit half a phone: one choice per row.
                   stacked
                   actions={ready && <>
                       <button type="button" className="button button-action" onClick={() => {
                           onClose()
                           onMake()
                       }}>
                           <FilmIcon size={22}/>
                           {t("video.make")}
                       </button>
                       <button type="button" className="button button-secondary" onClick={onClose}>{t("video.moment.later")}</button>
                   </>}
                   over={<div className="moment-flash" aria-hidden="true"/>}>
        <div className="moment-medal video-moment-medal">
            <div className="moment-rays" aria-hidden="true"/>
            <span className="moment-float video-moment-flag"><CountryFlag code={story.flag}/></span>
        </div>
        <p id={lineId} className="moment-name video-moment-line">
            {rich("video.moment.losing", {where: countryInOf(story.country)})}
        </p>
        <p className="moment-line video-moment-why">{t("video.moment.why")}</p>
    </Moment>
}
