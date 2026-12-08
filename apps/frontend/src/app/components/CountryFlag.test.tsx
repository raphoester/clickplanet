// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, render} from "@testing-library/react"
import CountryFlag from "./CountryFlag.tsx"
import {regions} from "@clickplanet/globe/atlas.ts"
import {ATLAS_SIZE, ATLAS_URL} from "../viewer/atlasAsset.ts"
import {Countries} from "../../domain/countries.ts"
import {useFlags} from "../flags/flagsStore.ts"

const BOX = {width: 1, height: 0.716}

afterEach(cleanup)

const flag = (container: HTMLElement) =>
    container.querySelector<HTMLElement>(".country-flag")
const sprite = (container: HTMLElement) =>
    container.querySelector<HTMLElement>(".country-flag-sprite")

const em = (value: string) => parseFloat(value)

describe("CountryFlag", () => {
    it("cuts the country's own region out of the atlas", () => {
        const {container} = render(<CountryFlag code="fr"/>)

        const fr = regions.get("fr")!
        const drawn = sprite(container)!.style
        const scale = em(drawn.width) / fr.width

        expect(drawn.backgroundImage).toBe(`url("${ATLAS_URL}")`)
        expect(drawn.backgroundSize)
            .toBe(`${ATLAS_SIZE.width * scale}em ${ATLAS_SIZE.height * scale}em`)
        expect(drawn.backgroundPosition)
            .toBe(`${-fr.x * scale}em ${-fr.y * scale}em`)
    })

    it("stands in a box the height of the capitals beside it", () => {
        const {container} = render(<CountryFlag code="fr"/>)

        expect(flag(container)!.style.width).toBe(`${BOX.width}em`)
        expect(flag(container)!.style.height).toBe(`${BOX.height}em`)
    })

    it("fits every flag inside that box, whatever its shape", () => {
        const drawn = Array.from(Countries.keys()).map(code => {
            const {container} = render(<CountryFlag code={code}/>)
            const style = sprite(container)!.style
            cleanup()
            return {code, width: em(style.width), height: em(style.height)}
        })

        const spilling = drawn.filter(d =>
            d.width > BOX.width + 1e-9 || d.height > BOX.height + 1e-9)
        expect(spilling).toEqual([])
        expect(drawn.every(d => d.width > 0 && d.height > 0)).toBe(true)
    })

    it("keeps a country's proportions", () => {
        const {container} = render(<CountryFlag code="np"/>)

        const np = regions.get("np")!
        const drawn = sprite(container)!.style
        expect(em(drawn.width) / em(drawn.height)).toBeCloseTo(np.width / np.height, 5)
    })

    it("centres a short flag with a margin, not with the box", () => {
        const {container} = render(<CountryFlag code="ne"/>)

        const drawn = sprite(container)!.style
        expect(em(drawn.marginTop)).toBeCloseTo((BOX.height - em(drawn.height)) / 2, 5)
    })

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

    it("draws nothing for no code", () => {
        const {container} = render(<CountryFlag code=""/>)
        expect(flag(container)).toBeNull()
    })

    it("leaves itself out of the accessibility tree, where the name already is", () => {
        const {container} = render(<CountryFlag code="fr"/>)
        expect(flag(container)!.getAttribute("aria-hidden")).toBe("true")
    })
})
