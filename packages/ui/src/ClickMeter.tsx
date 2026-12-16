import {forwardRef, ReactNode, useEffect, useImperativeHandle, useRef} from 'react'
import {ClickStock, nextClickProgress, now, refilling, tokensAt} from "./clickBudget.ts"
import "./ClickMeter.css"

export type ClickMeterProps = {
    budget: ClickStock
    // Keep a single bar even when the bank is small enough to draw individual clicks.
    continuous?: boolean
    // How many clicks the server refused: each new one shakes the meter.
    refusals: number
    label: string
    // The count's line in the app's words, around the number.
    line: (count: ReactNode) => ReactNode
    // The number of clicks as the app writes it: "12.5".
    number: (clicks: number) => string
    // Called each time the meter draws, with the page's clock: what the app shows beside it moves with it.
    onFrame?: (at: number) => void
    // The meter draws once more at this time of the page's clock, even full.
    wakeAt?: number
}

const MAX_PIPS = 12

export const LOW_CLICK_BALANCE = 3

// More than a click and a half gone between two readings: a trap sprung on the player's take.
const DRAINED_BY = 1.5

// The bank shows tenths of a click, so a click that takes half of one shows.
const STEP_MS = 100

// The count and its meter fill with the page's clock between two readings from the server.
export const ClickMeter = forwardRef<HTMLDivElement, ClickMeterProps>(function ClickMeter(
    {budget, continuous = false, refusals, label, line, number, onFrame, wakeAt},
    ref,
) {
    const bar = continuous || budget.capacity > MAX_PIPS
    const root = useRef<HTMLDivElement>(null)
    const count = useRef<HTMLSpanElement>(null)
    // What the bank held as the last reading was drawn: a drop of more than a click is a trap's, which flashes.
    const held = useRef<number | undefined>(undefined)
    const frameOf = useRef(onFrame)
    frameOf.current = onFrame
    const numberOf = useRef(number)
    numberOf.current = number
    useImperativeHandle(ref, () => root.current as HTMLDivElement)

    useEffect(() => {
        const box = root.current
        if (!box || refusals === 0) return

        box.classList.remove("click-budget-refused")
        // Forces a reflow, so a refusal mid-animation restarts it.
        void box.offsetWidth
        box.classList.add("click-budget-refused")

        const done = () => box.classList.remove("click-budget-refused")
        box.addEventListener("animationend", done, {once: true})
        return () => box.removeEventListener("animationend", done)
    }, [refusals])

    useEffect(() => {
        const box = root.current
        const label = count.current
        if (!box || !label) return

        let shown: number | undefined

        const before = held.current
        const after = tokensAt(budget, now())
        if (before !== undefined && before - after > DRAINED_BY) {
            box.classList.remove("click-budget-drained")
            void box.offsetWidth
            box.classList.add("click-budget-drained")
        }
        const flashed = () => box.classList.remove("click-budget-drained")
        box.addEventListener("animationend", flashed)

        const draw = (at: number) => {
            const tokens = tokensAt(budget, at)
            const whole = Math.floor(tokens)
            held.current = tokens

            box.style.setProperty("--click-budget-tokens", tokens.toFixed(3))

            if (bar) box.style.setProperty("--click-budget-next", nextClickProgress(budget, at).toFixed(3))

            frameOf.current?.(at)

            const tenths = tenthsOf(tokens)
            if (tenths === shown) return
            shown = tenths

            label.textContent = numberOf.current(tenths / 10)
            box.setAttribute("aria-valuenow", String(tenths / 10))
            box.setAttribute("aria-valuemin", String(Math.min(0, tenths / 10)))
            box.classList.toggle("click-budget-empty", whole <= 0)
            box.classList.toggle("click-budget-debt", tokens < 0)
            box.classList.toggle("click-budget-low", whole > 0 && whole <= LOW_CLICK_BALANCE)
            box.classList.toggle("click-budget-full", whole >= budget.capacity)
        }

        const reduced = window.matchMedia?.("(prefers-reduced-motion: reduce)").matches
        let frame: number | undefined
        let timer: ReturnType<typeof setTimeout> | undefined

        // Each frame only while the bank fills: a full one waits for the next budget, or for wakeAt.
        const tick = () => {
            frame = undefined
            timer = undefined
            // Decide whether to stop at the same instant we drew, so the final full tick cannot be skipped.
            const at = now()
            draw(at)
            if (refilling(budget, at)) {
                if (reduced) timer = setTimeout(tick, STEP_MS)
                else frame = requestAnimationFrame(tick)
                return
            }
            if (wakeAt !== undefined && at < wakeAt) timer = setTimeout(tick, wakeAt - at)
        }

        tick()

        return () => {
            if (frame !== undefined) cancelAnimationFrame(frame)
            clearTimeout(timer)
            box.removeEventListener("animationend", flashed)
        }
    }, [budget, bar, wakeAt])

    const tenths = tenthsOf(tokensAt(budget, now()))

    return <div
        ref={root}
        className="click-budget"
        role="meter"
        aria-valuemin={Math.min(0, tenths / 10)}
        aria-valuenow={tenths / 10}
        aria-valuemax={budget.capacity}
        aria-label={label}
        style={{"--click-budget-capacity": budget.capacity} as React.CSSProperties}>
        <div className="click-budget-count">
            {line(<span ref={count} className="click-budget-number">{number(tenths / 10)}</span>)}
        </div>

        {bar
            ? <div className="click-budget-bar"/>
            : <div className="click-budget-pips">
                {Array.from({length: budget.capacity}, (_, index) =>
                    <span
                        key={index}
                        className="click-budget-pip"
                        style={{"--click-budget-index": index} as React.CSSProperties}/>,
                )}
            </div>}
    </div>
})

// The bank in tenths of a click, never more than it holds.
function tenthsOf(tokens: number): number {
    return Math.floor(tokens * 10 + 1e-9)
}
