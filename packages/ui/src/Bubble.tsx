import {CSSProperties, ReactNode, RefObject, useLayoutEffect, useRef, useState} from 'react'
import {createPortal} from 'react-dom'
import './Bubble.css'

export const BUBBLE_MS = 3500

const MAX_WIDTH_PX = 240
const GAP_PX = 10
const EDGE_PX = 8
const ROOM_PX = 72

type Place = {
    left: number
    top: number
    arrow: number
    above: boolean
}

type Size = {width: number, height: number}

export type BubbleProps = {
    anchor: RefObject<HTMLElement | null>
    id?: string
    gap?: number
    // A bubble that lists things side by side is wider than one that says one thing. Never wider than the screen leaves.
    width?: number
    // A box it must not hide (the anchor's card): it stands above that box, or under it when the top has no room.
    clear?: RefObject<HTMLElement | null>
    onLost?: () => void
    children: ReactNode
}

export default function Bubble({anchor, id, gap = GAP_PX, width = MAX_WIDTH_PX, clear, onLost, children}: BubbleProps) {
    const bubble = useRef<HTMLDivElement>(null)
    const [size, setSize] = useState<Size | undefined>()
    const [place, setPlace] = useState<Place | undefined>()
    const widest = Math.min(width, window.innerWidth - 2 * EDGE_PX)

    useLayoutEffect(() => {
        setPlace(placeOver(anchor.current, clear?.current ?? null, gap, size ?? {width: widest, height: ROOM_PX - gap - EDGE_PX}))
    }, [anchor, clear, gap, widest, size, children])

    // Placed again on the size it gets: a short line is narrower than the width it may take, and centres on its own.
    useLayoutEffect(() => {
        const element = bubble.current
        if (!element || element.offsetWidth === 0) return
        if (size && size.width === element.offsetWidth && size.height === element.offsetHeight) return
        setSize({width: element.offsetWidth, height: element.offsetHeight})
    }, [place, size, children, widest])

    useLayoutEffect(() => {
        if (!onLost) return
        window.addEventListener("scroll", onLost, true)
        window.addEventListener("resize", onLost)
        return () => {
            window.removeEventListener("scroll", onLost, true)
            window.removeEventListener("resize", onLost)
        }
    }, [onLost])

    if (!place) return null

    // On the body: a panel that scrolls or clips would cut it.
    return createPortal(
        <div id={id}
             ref={bubble}
             role="status"
             className={place.above ? "bubble bubble--above" : "bubble"}
             style={{left: `${place.left}px`, top: `${place.top}px`, maxWidth: `${widest}px`, "--bubble-arrow": `${place.arrow}px`} as CSSProperties}>
            {children}
        </div>,
        document.body)
}

function placeOver(anchor: HTMLElement | null, clear: HTMLElement | null, gap: number, size: Size): Place | undefined {
    const box = anchor?.getBoundingClientRect()
    if (!box) return undefined
    const kept = clear?.getBoundingClientRect() ?? box
    const top = Math.min(box.top, kept.top)
    const bottom = Math.max(box.bottom, kept.bottom)

    const half = size.width / 2
    const middle = box.left + box.width / 2
    const left = Math.min(Math.max(middle, half + EDGE_PX), window.innerWidth - half - EDGE_PX)
    const above = top - gap - size.height >= EDGE_PX

    return {
        left,
        top: above ? top - gap : bottom + gap,
        arrow: middle - left,
        above,
    }
}
