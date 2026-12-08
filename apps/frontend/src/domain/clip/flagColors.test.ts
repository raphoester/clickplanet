import {describe, expect, it} from "vitest"
import {arrowColoursOf, Colour, coloursOf} from "./flagColors.ts"

const picture = (...stripes: [Colour, number][]) => stripes.flatMap(([{r, g, b}, count]) => Array.from({length: count}, () => [r, g, b, 255]).flat())

const RED = {r: 227, g: 10, b: 23}
const WHITE = {r: 255, g: 255, b: 255}
const GREEN = {r: 0, g: 108, b: 53}

describe("a flag's colours", () => {
    it("are the most of its picture first", () => {
        expect(coloursOf(picture([GREEN, 10], [RED, 30]))[0]).toEqual(RED)
    })

    it("put white last while it has another", () => {
        expect(coloursOf(picture([WHITE, 90], [RED, 10]))[0]).toEqual(RED)
        expect(coloursOf(picture([WHITE, 90]))[0]).toEqual(WHITE)
    })
})

describe("the arrows' colours", () => {
    it("give each leader its own hue, the next of its colours when one before it took the first", () => {
        const colours = arrowColoursOf(["tr", "it"], (leader) => leader === "tr" ? [RED, WHITE] : [RED, GREEN, WHITE])

        expect(colours.get("tr")).toMatch(/^hsl\(35\d /)
        expect(colours.get("it")).toMatch(/^hsl\(1[45]\d /)
    })
})
