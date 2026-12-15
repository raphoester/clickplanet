// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from 'vitest'
import {cleanup, render, screen} from '@testing-library/react'
import {useRef} from 'react'
import {FitOptions, useFitSteps} from '@clickplanet/ui/useFitSteps.ts'

// jsdom lays nothing out: the box is 100px wide and the words as wide as their step says.
const WIDTHS: Record<string, number> = {"": 160, small: 120, smaller: 90}

function Title({steps, options}: {steps: readonly string[], options?: FitOptions}) {
    const ref = useRef<HTMLHeadingElement | null>(null)
    useFitSteps(ref, steps, options)
    return <h2 ref={(element) => {
        ref.current = element
        if (!element) return
        Object.defineProperty(element, "clientWidth", {configurable: true, get: () => 100})
        Object.defineProperty(element, "scrollWidth", {configurable: true, get: () => {
            const step = element.dataset.fit ?? [...element.classList].find((name) => name in WIDTHS) ?? ""
            return WIDTHS[step]
        }})
    }}>A long country</h2>
}

beforeEach(() => {
    vi.stubGlobal("ResizeObserver", class {
        observe() {}
        disconnect() {}
    })
})

afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
})

describe("useFitSteps", () => {
    it("takes the first step that fits, as a class", () => {
        render(<Title steps={STEPS}/>)

        expect(screen.getByRole("heading").className).toBe("smaller")
    })

    it("can mark the step as data-fit", () => {
        render(<Title steps={STEPS} options={DATA}/>)

        expect(screen.getByRole("heading").dataset.fit).toBe("smaller")
        expect(screen.getByRole("heading").className).toBe("")
    })

    it("keeps the fallback when no step fits", () => {
        render(<Title steps={TOO_FEW} options={FALLBACK}/>)

        expect(screen.getByRole("heading").className).toBe("")
    })

    it("keeps the last step when no step fits and no fallback is said", () => {
        render(<Title steps={TOO_FEW}/>)

        expect(screen.getByRole("heading").className).toBe("small")
    })
})

const STEPS = ["", "small", "smaller"]
const TOO_FEW = ["", "small"]
const DATA: FitOptions = {mark: "data"}
const FALLBACK: FitOptions = {fallback: ""}
