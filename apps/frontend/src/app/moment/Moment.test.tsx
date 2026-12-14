// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {cleanup, render, screen, within} from "@testing-library/react"
import {useRef} from "react"
import Moment, {MomentMood} from "./Moment.tsx"
import {buttonsOverflow, titleOverflows} from "./fit.ts"

afterEach(cleanup)

function Shown({mood}: {mood?: MomentMood}) {
    const dialog = useRef<HTMLDivElement>(null)
    return <Moment dialog={dialog}
                   headId="head"
                   head="Level up!"
                   labelledBy="head name"
                   mood={mood}
                   actions={<button type="button" className="button button-gold">OK</button>}>
        <p id="name">Level 12</p>
    </Moment>
}

function sized(element: HTMLElement, box: {clientHeight?: number, clientWidth?: number, scrollWidth?: number}) {
    for (const [key, value] of Object.entries(box)) Object.defineProperty(element, key, {value, configurable: true})
    return element
}

describe("Moment", () => {
    it("is a dialog named by its title and its hero's line", () => {
        render(<Shown/>)
        expect(screen.getByRole("dialog", {name: "Level up! Level 12"})).toBeDefined()
    })

    it("puts the title first and the buttons last", () => {
        render(<Shown/>)
        const stage = screen.getByRole("dialog").querySelector(".moment-frame-stage")!
        expect(stage.firstElementChild!.textContent).toBe("Level up!")
        expect(within(stage.lastElementChild as HTMLElement).getByRole("button", {name: "OK"})).toBeDefined()
    })

    it("draws the default rays unless told the mood", () => {
        render(<><Shown/><Shown mood="quiet"/></>)
        expect(screen.getAllByRole("dialog").map((dialog) => dialog.dataset.mood)).toEqual(["default", "quiet"])
    })
})

describe("titleOverflows", () => {
    function head(box: {clientHeight: number, clientWidth: number, scrollWidth: number}) {
        const element = document.createElement("h2")
        element.style.fontSize = "48px"
        return sized(element, box)
    }

    it("keeps the big size for two lines", () => {
        expect(titleOverflows(head({clientHeight: 96, clientWidth: 358, scrollWidth: 358}))).toBe(false)
    })

    it("steps down for a third line", () => {
        expect(titleOverflows(head({clientHeight: 144, clientWidth: 358, scrollWidth: 358}))).toBe(true)
    })

    it("steps down for a word wider than the screen", () => {
        expect(titleOverflows(head({clientHeight: 48, clientWidth: 358, scrollWidth: 420}))).toBe(true)
    })
})

describe("buttonsOverflow", () => {
    function row(...widths: [number, number][]) {
        const element = document.createElement("div")
        for (const [clientWidth, scrollWidth] of widths) {
            const button = document.createElement("button")
            button.className = "button"
            element.append(sized(button, {clientWidth, scrollWidth}))
        }
        return element
    }

    it("keeps the big size when every word fits", () => {
        expect(buttonsOverflow(row([140, 120], [200, 180]))).toBe(false)
    })

    it("steps the whole row down when one word does not fit", () => {
        expect(buttonsOverflow(row([140, 160], [200, 180]))).toBe(true)
    })
})
