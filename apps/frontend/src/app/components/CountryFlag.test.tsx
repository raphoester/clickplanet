// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, render} from "@testing-library/react"
import CountryFlag from "./CountryFlag.tsx"
import {useFlags} from "../flags/flagsStore.ts"

afterEach(cleanup)

const sprite = (container: HTMLElement) =>
    container.querySelector<HTMLElement>(".country-flag-sprite")

const em = (value: string) => parseFloat(value)

describe("CountryFlag", () => {
    it("draws a plain grey flag for a code the atlas does not cover, and asks for the list once", async () => {
        const lister = {listFlags: vi.fn(async () => [])}
        useFlags.getState().serve(lister)
        await vi.waitFor(() => expect(useFlags.getState().read).toBe(true))
        lister.listFlags.mockClear()
        try {
            const {container, rerender} = render(<CountryFlag code="r-k3p9x2ma0b"/>)
            rerender(<CountryFlag code="r-k3p9x2ma0b"/>)

            const drawn = sprite(container)!
            expect(drawn.classList).toContain("country-flag-blank")
            expect(drawn.style.backgroundImage).toBe("")
            expect(em(drawn.style.width)).toBeGreaterThan(em(drawn.style.height))
            expect(lister.listFlags).toHaveBeenCalledTimes(1)
            expect(lister.listFlags).toHaveBeenCalledWith(true)
        } finally {
            useFlags.getState().serve(undefined)
        }
    })

    it("draws a sold flag from its own picture, at its picture's shape", async () => {
        const picture = {url: "https://media.clickplanet.lol/flags/pictures/ab.png", width: 768, height: 384, stretch: false, focusX: 0.5, focusY: 0.5}
        useFlags.getState().serve({listFlags: async () => [{code: "r-k3p9x2ma0b", name: "Bavaria", closed: false, sold: {picture, endsAt: 1}}]})
        try {
            await vi.waitFor(() => expect(useFlags.getState().read).toBe(true))
            const {container} = render(<CountryFlag code="r-k3p9x2ma0b"/>)

            const drawn = sprite(container)!
            expect(drawn.classList).not.toContain("country-flag-blank")
            expect(drawn.style.backgroundImage).toBe(`url("${picture.url}")`)
            expect(em(drawn.style.width) / em(drawn.style.height)).toBeCloseTo(2, 5)
        } finally {
            useFlags.getState().serve(undefined)
        }
    })

})
