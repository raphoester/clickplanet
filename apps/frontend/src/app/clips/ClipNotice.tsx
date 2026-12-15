import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {Appearance, Platform} from "../../backends/clips.ts"
import {watchLinksOf} from "../../domain/clipAppearances.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import {PlayIcon, TikTokIcon, YouTubeIcon} from "@clickplanet/ui/icons.tsx"
import Art from "../art/Art.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import {Key} from "../../i18n/translator.ts"
import {t} from "../../i18n/page.ts"
import Moment from "../moment/Moment.tsx"
import MomentMedal from "../moment/MomentMedal.tsx"
import "./ClipNotice.css"

const WATCH_ON: Record<Platform, Key> = {
    tiktok: "clip.watchOnTikTok",
    youtube: "clip.watchOnYouTube",
}

export type ClipNoticeProps = {
    appearance: Appearance
    play: PlaySound
    // The player's own video is offered under the clip it is in.
    onMakeVideo?: () => void
    onClose: () => void
}

export default function ClipNotice({appearance, play, onMakeVideo, onClose}: ClipNoticeProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const titleId = useId()
    const [ready, setReady] = useState(false)
    const links = watchLinksOf(appearance)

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
                   head={t("clip.inAClip")}
                   labelledBy={`${headId} ${titleId}`}
                   className="clip-notice"
                   style={timing}
                   // Its labels are long ("Watch on TikTok"): one per row, even with two choices.
                   stacked
                   actions={ready && <>
                       {links.map((link, i) => <a key={link.platform}
                                                  className={`button ${i === 0 ? "button-action" : "button-secondary"}`}
                                                  href={link.url}
                                                  target="_blank"
                                                  rel="noopener noreferrer"
                                                  onClick={onClose}>
                           <PlatformIcon platform={link.platform}/>
                           {t(WATCH_ON[link.platform])}
                       </a>)}
                       {onMakeVideo && <button type="button" className="button button-secondary" onClick={() => {
                           onClose()
                           onMakeVideo()
                       }}>
                           <Art name="video" size={26}/>
                           {t("clip.makeYours")}
                       </button>}
                       <button type="button" className="button button-secondary" onClick={onClose}>{t("common.close")}</button>
                   </>}
                   over={<div className="moment-flash" aria-hidden="true"/>}>
        <MomentMedal spin={false}>
            <span className="clip-notice-disc" aria-hidden="true"><PlayIcon size={110}/></span>
        </MomentMedal>
        <p id={titleId} className="moment-name clip-notice-title">{appearance.title}</p>
    </Moment>
}

function PlatformIcon({platform}: {platform: Platform}) {
    switch (platform) {
        case "tiktok":
            return <TikTokIcon size={22}/>
        case "youtube":
            return <YouTubeIcon size={22}/>
    }
}
