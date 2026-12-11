// @vitest-environment jsdom
import {describe, expect, it} from "vitest"
import * as THREE from "three"
import {createClickPlates, type PlateBox, plateOpacity, shownPlates} from "./clickPlates.ts"

const box = (left: number, top: number, width = 60, height = 20): PlateBox => ({left, top, right: left + width, bottom: top + height})

describe("shownPlates", () => {
    it("shows plates that keep apart", () => {
        expect(shownPlates([box(0, 0), box(100, 0), box(0, 40)])).toEqual([true, true, true])
    })

    it("hides a plate that would cover one shown before it", () => {
        expect(shownPlates([box(0, 0), box(30, 10)])).toEqual([true, false])
    })

    it("hides a plate that would touch one shown before it", () => {
        expect(shownPlates([box(0, 0), box(61, 0)])).toEqual([true, false])
        expect(shownPlates([box(0, 0), box(63, 0)])).toEqual([true, true])
    })

    it("measures a plate against the shown ones only, so a hidden plate hides nothing", () => {
        expect(shownPlates([box(0, 0), box(50, 0), box(100, 0)])).toEqual([true, false, true])
    })

    it("shows the first of a pile and hides the rest", () => {
        expect(shownPlates([box(10, 10), box(12, 11), box(9, 14), box(15, 8)])).toEqual([true, false, false, false])
    })
})

describe("plateOpacity", () => {
    const times = {shownSeconds: 8, fadeSeconds: 2}

    it("is whole while shown, then fades to nothing", () => {
        expect(plateOpacity(0, times)).toBe(1)
        expect(plateOpacity(7.9, times)).toBe(1)
        expect(plateOpacity(9, times)).toBeCloseTo(0.5)
        expect(plateOpacity(10, times)).toBeLessThanOrEqual(0)
    })
})

describe("a plate at a point", () => {
    const times = {shownSeconds: 8, fadeSeconds: 2}
    // On a 200 px canvas, the point facing the camera is its middle: a 60 by 20 plate over it spans 70 to 130 across
    // and 64 to 84 down, its foot 16 px over the point.
    const SIZE = 200
    const facing = {x: 0, y: 0, z: 1}
    const camera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 10)
    camera.position.set(0, 0, 5)
    camera.lookAt(0, 0, 0)
    camera.updateMatrixWorld()

    // jsdom lays nothing out: the plate's size is set by hand.
    const written = (element: HTMLElement) => {
        element.textContent = "Ana"
        Object.defineProperty(element, "offsetWidth", {value: 60})
        Object.defineProperty(element, "offsetHeight", {value: 20})
        return element
    }

    it("is the plate shown there, once an update has placed it", () => {
        const plates = createClickPlates(document.createElement("div"), times)
        const ana = written(plates.show("ana", facing, 0).element)
        expect(plates.at(100, 70)).toBeUndefined()

        plates.update(0, camera, SIZE, SIZE)

        expect(plates.at(100, 70)).toBe(ana)
        expect(plates.at(71, 65)).toBe(ana)
        expect(plates.at(100, 90)).toBeUndefined()
        expect(plates.at(65, 70)).toBeUndefined()
    })

    it("is none for a plate hidden by an older one", () => {
        const plates = createClickPlates(document.createElement("div"), times)
        const ana = written(plates.show("ana", facing, 0).element)
        written(plates.show("bo", {x: 0.1, y: 0, z: Math.sqrt(0.99)}, 0).element)

        plates.update(0, camera, SIZE, SIZE)

        expect(plates.at(100, 70)).toBe(ana)
        expect(plates.at(135, 70)).toBeUndefined()
    })

    it("is none for a plate behind the globe", () => {
        const plates = createClickPlates(document.createElement("div"), times)
        written(plates.show("ana", {x: 0, y: 0, z: -1}, 0).element)

        plates.update(0, camera, SIZE, SIZE)

        expect(plates.at(100, 70)).toBeUndefined()
    })

    it("is none once the plate is gone", () => {
        const plates = createClickPlates(document.createElement("div"), times)
        written(plates.show("ana", facing, 0).element)
        plates.update(0, camera, SIZE, SIZE)

        plates.update(10, camera, SIZE, SIZE)

        expect(plates.at(100, 70)).toBeUndefined()
    })
})
