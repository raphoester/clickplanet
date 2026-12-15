// @vitest-environment jsdom
import {describe, expect, it} from "vitest"
import * as THREE from "three"
import {createClashPins} from "./clashPins.ts"

describe("createClashPins", () => {
    it("holds the events of a pin and of everything drawn in it, never the globe's own", () => {
        const container = document.createElement("div")
        const canvas = document.createElement("canvas")
        container.append(canvas)
        const pins = createClashPins(container)
        const element = document.createElement("div")
        const join = document.createElement("button")
        element.append(join)
        pins.show([{element, centre: new THREE.Vector3(0, 0, 1)}])

        expect(pins.holds(element)).toBe(true)
        expect(pins.holds(join)).toBe(true)
        expect(pins.holds(canvas)).toBe(false)
        expect(pins.holds(container)).toBe(false)
        expect(pins.holds(null)).toBe(false)
    })

    it("lets go of a pin once it is gone", () => {
        const pins = createClashPins(document.createElement("div"))
        const element = document.createElement("div")
        pins.show([{element, centre: new THREE.Vector3(0, 0, 1)}])
        pins.show([])

        expect(pins.holds(element)).toBe(false)
    })
})
