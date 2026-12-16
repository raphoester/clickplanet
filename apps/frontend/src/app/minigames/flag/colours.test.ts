import {Color} from "three"
import {beforeEach, describe, expect, it, vi} from "vitest"
import {pictureColours} from "@clickplanet/globe/flagPictureColours.ts"
import atlas from "@flag-atlas/atlas.json"
import palettes from "@flag-atlas/flagPalette.json"
import {flightColours} from "./colours.ts"

vi.mock("@clickplanet/globe/flagPictureColours.ts", () => ({pictureColours: vi.fn()}))
vi.mock("../../flags/flagsStore.ts", () => ({
    flagCatalog: () => ({pictureOf: (code: string) => code.startsWith("r-") ? {url: "/" + code} : undefined}),
}))

function luminance(hex: string) {
    const {r, g, b} = new Color(hex)
    return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

describe("Flag Chase flight colours", () => {
    beforeEach(() => {
        vi.mocked(pictureColours).mockReset()
    })

    it("leaves green to Brazil, gold to Germany and the red disc to Japan regardless of the pilot", async () => {
        expect(await flightColours(["bg", "de", "jp", "br"])).toEqual(["#ffffff", "#ffd323", "#ff5055", "#36e782"])
        expect(await flightColours(["jp", "br", "bg", "de"])).toEqual(["#ff5055", "#36e782", "#ffffff", "#ffd323"])
        expect(await flightColours(["jp", "jp", "br"])).toEqual(["#ff5055", "#ff5055", "#36e782"])
    })

    it("has bright built-in paints for the entire atlas without loading any pictures", async () => {
        expect(Object.keys(palettes).sort()).toEqual(Object.keys(atlas).sort())
        const panel = luminance("#152341")
        for (const code of Object.keys(atlas)) {
            const [colour] = await flightColours([code])
            expect(colour).toMatch(/^#[0-9a-f]{6}$/)
            expect((luminance(colour) + 0.05) / (panel + 0.05), code).toBeGreaterThan(3)
        }
        expect(pictureColours).not.toHaveBeenCalled()
    })

    it("finds distinct, readable shades even when four flags share the same colours", async () => {
        const panel = luminance("#152341")
        for (const codes of [["jp", "ca", "ch", "pl"], ["cn", "tr", "ma", "im"], ["fr", "gb", "nl", "us"], ["eu", "fm", "mp", "so"]]) {
            const colours = await flightColours(codes)
            expect(new Set(colours).size).toBe(4)
            for (const colour of colours) expect((luminance(colour) + 0.05) / (panel + 0.05)).toBeGreaterThan(3)
            expect(await flightColours(codes.slice().reverse())).toEqual(colours.slice().reverse())
        }
    })

    it("uses the custom flag's leading hue, ignoring noisy trailing colours", async () => {
        vi.mocked(pictureColours).mockResolvedValue([{r: 12, g: 40, b: 125}, {r: 0, g: 255, b: 0}])
        expect(await flightColours(["r-0123456789", "jp"])).toEqual(["#5599ff", "#ff5055"])
        expect(pictureColours).toHaveBeenCalledTimes(1)
        expect(pictureColours).toHaveBeenCalledWith("/r-0123456789")
    })

    it("keeps unavailable flags distinct from the known teams", async () => {
        vi.mocked(pictureColours).mockResolvedValueOnce([]).mockRejectedValueOnce(new Error("blocked"))
        const teams = ["r-0123456789", "r-abcdefghij", "xx", "jp"]
        const colours = await flightColours(teams)
        expect(new Set(colours).size).toBe(4)
        expect(colours[3]).toBe("#ff5055")
    })

    it("lets a match start if a custom picture hangs", async () => {
        vi.useFakeTimers()
        try {
            vi.mocked(pictureColours).mockReturnValue(new Promise(() => {}))
            const colours = flightColours(["r-abcdefghij", "de"])
            await vi.advanceTimersByTimeAsync(500)
            expect(new Set(await colours).size).toBe(2)
        } finally {
            vi.useRealTimers()
        }
    })
})
