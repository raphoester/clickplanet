import {CSSProperties, ReactNode, RefObject, useLayoutEffect, useRef, useState} from "react"
import {createPortal} from "react-dom"
import {buttonsOverflow, buttonsWrap, titleOverflows} from "./fit.ts"
import "./Moment.css"

// The default sunburst is yellow and pink, a battle's is orange, and a loss has none.
export type MomentMood = "default" | "battle" | "quiet"

export type MomentProps = {
    dialog: RefObject<HTMLDivElement>
    headId: string
    head: ReactNode
    // The ids that name the dialog, the head's first.
    labelledBy: string
    mood?: MomentMood
    className?: string
    style?: CSSProperties
    // The buttons, at the bottom: the main one, and a navy second choice beside it.
    actions?: ReactNode
    // More than two choices: the buttons stack, the main one on top.
    stacked?: boolean
    // Drawn over the stage: a flash, a close icon.
    over?: ReactNode
    // The hero, then its lines or a panel of rows.
    children?: ReactNode
}

// Every full-screen moment's frame: an opaque ground with its sunburst and halftone, the title at the top, the hero
// and its lines in the middle, the buttons at the bottom. Behaviour (what closes it, when its buttons show) is the
// moment's own.
export default function Moment({dialog, headId, head, labelledBy, mood = "default", className, style, actions, stacked, over, children}: MomentProps) {
    const headRef = useRef<HTMLHeadingElement>(null)
    const actionsRef = useRef<HTMLDivElement>(null)
    useStepDown(headRef, titleOverflows)
    useStepDown(actionsRef, buttonsOverflow, buttonsWrap)

    return createPortal(
        <div ref={dialog}
             className={className ? `moment-frame ${className}` : "moment-frame"}
             data-mood={mood}
             role="dialog"
             aria-modal="true"
             aria-labelledby={labelledBy}
             tabIndex={-1}
             style={style}>
            <div className="moment-frame-ground" aria-hidden="true"/>
            <div className="moment-frame-stage">
                <h2 ref={headRef} id={headId} className="moment-frame-head">{head}</h2>
                <div className="moment-frame-body">{children}</div>
                <div ref={actionsRef} className={stacked ? "moment-frame-actions moment-frame-actions--stacked" : "moment-frame-actions"}>{actions}</div>
            </div>
            {over}
        </div>,
        document.body,
    )
}

// Measures with the big size, and marks the element data-step="down" when it does not fit, then data-wrap when its
// words still take more than one line. Again on each render (the buttons show late), on a resize and once the fonts
// are in.
function useStepDown(ref: RefObject<HTMLElement | null>, overflows: (element: HTMLElement) => boolean, wraps?: (element: HTMLElement) => boolean) {
    const [, setFontsIn] = useState(false)

    useLayoutEffect(() => {
        const element = ref.current
        if (!element) return
        const fit = () => {
            element.removeAttribute("data-step")
            element.removeAttribute("data-wrap")
            if (!overflows(element)) return
            element.setAttribute("data-step", "down")
            if (wraps?.(element)) element.setAttribute("data-wrap", "")
        }
        fit()
        window.addEventListener("resize", fit)
        return () => window.removeEventListener("resize", fit)
    })

    useLayoutEffect(() => {
        let gone = false
        document.fonts?.ready.then(() => {
            if (!gone) setFontsIn(true)
        })
        return () => {
            gone = true
        }
    }, [])
}
