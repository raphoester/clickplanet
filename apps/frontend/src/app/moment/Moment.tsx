import {CSSProperties, ReactNode, RefObject, useLayoutEffect, useRef, useState} from "react"
import {createPortal} from "react-dom"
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
    // Drawn over the stage: a flash, a close icon.
    over?: ReactNode
    // The hero, then its lines or a panel of rows.
    children?: ReactNode
}

// Every full-screen moment's frame: an opaque ground with its sunburst and halftone, the title at the top, the hero
// and its lines in the middle, the buttons at the bottom. Behaviour (what closes it, when its buttons show) is the
// moment's own.
export default function Moment({dialog, headId, head, labelledBy, mood = "default", className, style, actions, over, children}: MomentProps) {
    const headRef = useRef<HTMLHeadingElement>(null)
    const actionsRef = useRef<HTMLDivElement>(null)
    useStepDown(headRef, titleOverflows)
    useStepDown(actionsRef, buttonsOverflow)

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
                <div ref={actionsRef} className="moment-frame-actions">{actions}</div>
            </div>
            {over}
        </div>,
        document.body,
    )
}

// The title is one size, a step smaller when its words take more than two lines or a word is wider than the screen.
export function titleOverflows(head: HTMLElement): boolean {
    const style = getComputedStyle(head)
    const size = parseFloat(style.fontSize)
    if (!size) return false
    const text = head.clientHeight - parseFloat(style.paddingTop || "0") - parseFloat(style.paddingBottom || "0")
    return Math.round(text / size) > 2 || head.scrollWidth > head.clientWidth + 1
}

// Every button of the row is one size, a step smaller when one of their words does not fit.
export function buttonsOverflow(row: HTMLElement): boolean {
    return [...row.querySelectorAll<HTMLElement>(".button")].some((button) => button.scrollWidth > button.clientWidth + 1)
}

// Measures with the big size, and marks the element data-step="down" when it does not fit. Again on each render (the
// buttons show late), on a resize and once the fonts are in.
function useStepDown(ref: RefObject<HTMLElement | null>, overflows: (element: HTMLElement) => boolean) {
    const [, setFontsIn] = useState(false)

    useLayoutEffect(() => {
        const element = ref.current
        if (!element) return
        const fit = () => {
            element.removeAttribute("data-step")
            if (overflows(element)) element.setAttribute("data-step", "down")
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
