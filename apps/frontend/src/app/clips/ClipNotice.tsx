import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {createPortal} from "react-dom"
import {Appearance, Platform} from "../../backends/clips.ts"
import {watchLinksOf} from "../../domain/clipAppearances.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import {FilmIcon, PlayIcon, TikTokIcon, YouTubeIcon} from "@clickplanet/ui/icons.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import {Key} from "../../i18n/translator.ts"
import {t} from "../../i18n/page.ts"
import "../titles/TitleUnlocked.css"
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

    return createPortal(
        <div ref={dialog}
             className="title-reveal clip-notice"
             role="dialog"
             aria-modal="true"
             aria-labelledby={`${headId} ${titleId}`}
             tabIndex={-1}
             style={timing}>
            <div className="title-reveal-stage">
                <h2 id={headId} className="title-reveal-head clip-notice-head">{t("clip.inAClip")}</h2>
                <div className="title-reveal-medal">
                    <div className="title-reveal-rays" aria-hidden="true"/>
                    <div className="title-reveal-wave" aria-hidden="true"/>
                    <span className="title-reveal-float">
                        <span className="clip-notice-disc" aria-hidden="true"><PlayIcon size={110}/></span>
                    </span>
                </div>
                <p id={titleId} className="title-reveal-name clip-notice-title">{appearance.title}</p>
                <div className="title-reveal-actions clip-notice-actions">
                    {ready && <>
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
                            <FilmIcon size={22}/>
                            {t("clip.makeYours")}
                        </button>}
                        <button type="button" className="button button-secondary" onClick={onClose}>{t("common.close")}</button>
                    </>}
                </div>
            </div>
            <div className="title-reveal-flash" aria-hidden="true"/>
        </div>,
        document.body,
    )
}

function PlatformIcon({platform}: {platform: Platform}) {
    switch (platform) {
        case "tiktok":
            return <TikTokIcon size={22}/>
        case "youtube":
            return <YouTubeIcon size={22}/>
    }
}
