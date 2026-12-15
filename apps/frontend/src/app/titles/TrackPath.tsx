import {CSSProperties, useLayoutEffect, useRef} from "react"
import {TitleTrack} from "../../backends/progression.ts"
import TitleEmblem from "./TitleEmblem.tsx"
import TitleName from "./TitleName.tsx"
import {filledOf, leftLabel, stepLabel} from "./titleArt.ts"
import {stepTrackNamesDown, useSmallTrackNames} from "./trackNames.ts"
import "./Titles.css"

const SHOWN = 3
const NAME_LINES = 2

export default function TrackPath({track}: {track: TitleTrack}) {
    const scroller = useRef<HTMLDivElement>(null)
    const small = useSmallTrackNames()
    const next = track.steps.findIndex((step) => !step.earned)
    const focus = next === -1 ? track.steps.length - 1 : next
    const shown = Math.min(SHOWN, track.steps.length)

    useLayoutEffect(() => {
        const element = scroller.current
        if (!element) return
        const step = element.querySelector<HTMLElement>(".track-path-step")
        if (!step) return
        const first = Math.min(Math.max(0, focus - 1), track.steps.length - shown)
        const rtl = getComputedStyle(element).direction === "rtl"
        element.scrollLeft = (rtl ? -1 : 1) * first * step.offsetWidth
    }, [focus, shown, track.steps.length])

    useLayoutEffect(() => {
        const element = scroller.current
        if (!element || small) return
        let live = true
        const fit = () => {
            if (live && namesOverflow(element)) stepTrackNamesDown()
        }
        if (document.fonts) void document.fonts.ready.then(fit)
        else fit()
        return () => {
            live = false
        }
    }, [small, track])

    const nextStep = next === -1 ? undefined : track.steps[next]
    const style = {"--track-steps": track.steps.length, "--track-shown": shown} as CSSProperties
    return <section className="panel-box track-path" aria-label={track.name}>
        <div className="track-path-head">
            <h3 className="track-path-name">{track.name}</h3>
            {nextStep && <span className="track-path-left">
                {leftLabel(track.id, Math.max(0, nextStep.threshold - track.progress), nextStep.title.name, track.progress)}
            </span>}
        </div>
        <div className={track.steps.length > shown ? "track-path-scroll track-path-scroll-more" : "track-path-scroll"}
             ref={scroller} style={style}>
            <div className={small ? "track-path-steps track-path-steps-small" : "track-path-steps"}>
                <div className="track-path-bar" aria-hidden="true">
                    <div className="track-path-bar-filled" style={{inlineSize: `${filledOf(track) * 100}%`}}/>
                </div>
                <ol className="track-path-list">
                    {track.steps.map((step, i) =>
                        <li key={step.title.id}
                            className={`track-path-step${step.earned ? " track-path-step-earned" : ""}${i === next ? " track-path-step-next" : ""}`}
                            aria-current={i === next ? "step" : undefined}>
                            <span className={i === next ? "track-path-medal title-pulse" : "track-path-medal"}>
                                <TitleEmblem title={step.title} size={56} locked={!step.earned}/>
                            </span>
                            <TitleName className="track-path-step-name" title={step.title}/>
                            <span className="track-path-step-threshold">{stepLabel(track.id, step.threshold)}</span>
                        </li>)}
                </ol>
            </div>
        </div>
    </section>
}

// A name longer than two lines, or a word wider than its column, steps every track's names down one size.
function namesOverflow(element: HTMLElement): boolean {
    return [...element.querySelectorAll<HTMLElement>(".track-path-step-name")].some((name) => {
        const style = getComputedStyle(name)
        const line = parseFloat(style.lineHeight)
        const height = name.clientHeight - parseFloat(style.paddingTop)
        return name.scrollWidth > name.clientWidth + 1 || (line > 0 && height > line * NAME_LINES + 1)
    })
}
