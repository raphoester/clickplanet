import {describe, expect, it} from "vitest"
import {DEFAULT_DISPLAY_SETTINGS, parseDisplaySettings} from "./displaySettings.ts"

describe("parseDisplaySettings", () => {
    it("starts with each holder's flag and the sharp globe", () => {
        expect(parseDisplaySettings(null)).toEqual({mapView: "split", rendering: "sharp", clickEffects: true, playerTags: true})
        expect(DEFAULT_DISPLAY_SETTINGS).toEqual({mapView: "split", rendering: "sharp", clickEffects: true, playerTags: true})
    })

    it("reads back what was saved", () => {
        for (const mapView of ["big", "split", "tiles"]) {
            for (const rendering of ["sharp", "soft"]) {
                for (const clickEffects of [true, false]) {
                    const saved = {mapView, rendering, clickEffects, playerTags: !clickEffects}
                    expect(parseDisplaySettings(JSON.stringify(saved))).toEqual(saved)
                }
            }
        }
    })

    it("drops the Map setting saved before the zoom chose the provinces, and keeps the rest", () => {
        for (const divisions of ["countries", "provinces"]) {
            expect(parseDisplaySettings(JSON.stringify({mapView: "big", divisions, rendering: "soft"})))
                .toEqual({mapView: "big", rendering: "soft", clickEffects: true, playerTags: true})
        }
    })

    it("gives the flags saved by the old switch the default look, and keeps the tiles", () => {
        expect(parseDisplaySettings(JSON.stringify({mapView: "flags", rendering: "soft"})).mapView).toBe("split")
        expect(parseDisplaySettings(JSON.stringify({mapView: "tiles", rendering: "soft"})).mapView).toBe("tiles")
    })

    it("gives the plain globe saved while HD was off by default the sharp globe, and keeps the map view", () => {
        expect(parseDisplaySettings(JSON.stringify({mapView: "tiles", rendering: "plain"})))
            .toEqual({mapView: "tiles", rendering: "sharp", clickEffects: true, playerTags: true})
    })

    it("falls back to the default for anything it cannot read", () => {
        expect(parseDisplaySettings("not json")).toEqual(DEFAULT_DISPLAY_SETTINGS)
        expect(parseDisplaySettings("\"tiles\"")).toEqual(DEFAULT_DISPLAY_SETTINGS)
        expect(parseDisplaySettings("null")).toEqual(DEFAULT_DISPLAY_SETTINGS)
    })

    it("keeps each setting it can read, and defaults the other", () => {
        expect(parseDisplaySettings(JSON.stringify({mapView: "tiles", rendering: "blurry", clickEffects: "yes"})))
            .toEqual({mapView: "tiles", rendering: "sharp", clickEffects: true, playerTags: true})
        expect(parseDisplaySettings(JSON.stringify({rendering: "soft", clickEffects: false})))
            .toEqual({mapView: "split", rendering: "soft", clickEffects: false, playerTags: true})
        expect(parseDisplaySettings(JSON.stringify({playerTags: false})))
            .toEqual({...DEFAULT_DISPLAY_SETTINGS, playerTags: false})
    })
})
