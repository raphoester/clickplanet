// @vitest-environment jsdom
import {cleanup, render, screen} from "@testing-library/react"
import {afterEach, expect, it} from "vitest"
import {ShekelAmount} from "./ShekelAmount.tsx"
import {ShekelPile} from "./ShekelArt.tsx"

afterEach(cleanup)

it("keeps all five piles and the counter self-contained when another wallet closes", () => {
    const wallet = <>
        {[0, 1, 2, 3, 4].map(tier => <ShekelPile key={tier} tier={tier}/>)}
        <ShekelAmount amount={1875}/>
    </>
    const first = render(wallet)
    const second = render(wallet)
    const ids = [...document.querySelectorAll("[id]")].map(element => element.id)
    expect(new Set(ids).size).toBe(ids.length)
    first.unmount()

    expect(screen.getByRole("img", {name: "1,875 Shekels"}).textContent).toBe("1,875")
    const pictures = second.container.querySelectorAll("svg")
    expect(pictures).toHaveLength(6)
    for (const svg of pictures) {
        expect(svg.getAttribute("aria-hidden")).toBe("true")
        expect(svg.querySelector("image, foreignObject, animate, animateMotion, animateTransform, a, [tabindex]")).toBeNull()
        const uses = svg.querySelectorAll("use")
        if (svg.matches(".shekel-pile")) expect(uses.length).toBeGreaterThan(0)
        for (const use of uses) {
            const href = use.getAttribute("href") ?? ""
            expect(href.startsWith("#")).toBe(true)
            expect(svg.contains(document.getElementById(href.slice(1)))).toBe(true)
        }
    }
})
