// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from 'vitest'
import {cleanup, fireEvent, render, screen} from '@testing-library/react'
import {useRef} from 'react'
import Bubble from '@clickplanet/ui/Bubble.tsx'

const OFFSET_WIDTH = Object.getOwnPropertyDescriptor(HTMLElement.prototype, "offsetWidth")!
const OFFSET_HEIGHT = Object.getOwnPropertyDescriptor(HTMLElement.prototype, "offsetHeight")!

afterEach(() => {
    cleanup()
    Object.defineProperty(HTMLElement.prototype, "offsetWidth", OFFSET_WIDTH)
    Object.defineProperty(HTMLElement.prototype, "offsetHeight", OFFSET_HEIGHT)
})

const boxed = (box: Partial<DOMRect>) => () => ({left: 0, top: 0, width: 0, height: 0, right: 0, bottom: 0, ...box}) as DOMRect

function Anchored({box, card, onLost}: {box: Partial<DOMRect>, card?: Partial<DOMRect>, onLost?: () => void}) {
    const anchor = useRef<HTMLButtonElement | null>(null)
    const clear = useRef<HTMLDivElement | null>(null)
    return <>
        <div ref={(element) => {
            clear.current = element
            if (element && card) element.getBoundingClientRect = boxed(card)
        }}/>
        <button ref={(element) => {
            anchor.current = element
            if (element) element.getBoundingClientRect = boxed(box)
        }}>Slot</button>
        <Bubble anchor={anchor} clear={card ? clear : undefined} onLost={onLost}>Tap one of your tiles</Bubble>
    </>
}

// jsdom lays nothing out: a bubble is as big as a test says.
function sized(width: number, height: number) {
    Object.defineProperty(HTMLElement.prototype, "offsetWidth", {configurable: true, get() { return this.classList.contains("bubble") ? width : 0 }})
    Object.defineProperty(HTMLElement.prototype, "offsetHeight", {configurable: true, get() { return this.classList.contains("bubble") ? height : 0 }})
}

describe("Bubble", () => {
    it("says its line over the element it points at", () => {
        render(<Anchored box={{left: 200, width: 40, top: 500, bottom: 540}}/>)

        const bubble = screen.getByRole("status")
        expect(bubble.textContent).toBe("Tap one of your tiles")
        expect(bubble.className).toContain("bubble--above")
        expect(bubble.style.left).toBe("220px")
        expect(bubble.style.top).toBe("490px")
    })

    it("goes under an element at the top of the screen", () => {
        render(<Anchored box={{left: 200, width: 40, top: 10, bottom: 50}}/>)

        const bubble = screen.getByRole("status")
        expect(bubble.className).not.toContain("bubble--above")
        expect(bubble.style.top).toBe("60px")
    })

    it("stays on the screen and still points at an element at its edge", () => {
        render(<Anchored box={{left: window.innerWidth - 30, width: 20, top: 500, bottom: 540}}/>)

        const bubble = screen.getByRole("status")
        expect(Number.parseFloat(bubble.style.left)).toBe(window.innerWidth - 128)
        expect(bubble.style.getPropertyValue("--bubble-arrow")).toBe("108px")
    })

    it("is drawn on the body, out of whatever clips its element", () => {
        const {container} = render(<Anchored box={{left: 200, width: 40, top: 500, bottom: 540}}/>)

        expect(container.querySelector(".bubble")).toBeNull()
        expect(document.body.querySelector(".bubble")).toBeTruthy()
    })

    it("says when the page moved under it", () => {
        const onLost = vi.fn()
        render(<Anchored box={{left: 200, width: 40, top: 500, bottom: 540}} onLost={onLost}/>)

        fireEvent.scroll(window)
        fireEvent(window, new Event("resize"))

        expect(onLost).toHaveBeenCalledTimes(2)
    })

    it("centres on the width it gets, not the width it may take", () => {
        sized(100, 40)
        render(<Anchored box={{left: window.innerWidth - 30, width: 20, top: 500, bottom: 540}}/>)

        const bubble = screen.getByRole("status")
        expect(Number.parseFloat(bubble.style.left)).toBe(window.innerWidth - 58)
        expect(bubble.style.getPropertyValue("--bubble-arrow")).toBe("38px")
    })

    it("stands above the box it must not hide", () => {
        sized(100, 40)
        render(<Anchored box={{left: 200, width: 40, top: 350, bottom: 390}} card={{top: 300, bottom: 400}}/>)

        const bubble = screen.getByRole("status")
        expect(bubble.className).toContain("bubble--above")
        expect(bubble.style.top).toBe("290px")
    })

    it("goes under the box it must not hide when the top has no room", () => {
        sized(100, 40)
        render(<Anchored box={{left: 200, width: 40, top: 50, bottom: 90}} card={{top: 20, bottom: 120}}/>)

        const bubble = screen.getByRole("status")
        expect(bubble.className).not.toContain("bubble--above")
        expect(bubble.style.top).toBe("130px")
    })
})
