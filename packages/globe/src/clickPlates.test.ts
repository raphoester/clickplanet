// @vitest-environment jsdom
import {describe, expect, it, vi} from "vitest"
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

    it("fades in place until the older plate expires and frees the spot", () => {
        const plates = createClickPlates(document.createElement("div"), times)
        const ana = written(plates.show("ana", facing, 0).element)
        const bo = written(plates.show("bo", facing, 3).element)
        plates.update(3, camera, SIZE, SIZE)
        const project = vi.spyOn(THREE.Vector3.prototype, "project")
        try {
            expect(plates.update(9, camera, SIZE, SIZE)).toBe("fading")
            expect(ana.style.opacity).toBe("0.5")
            expect(plates.at(100, 70)).toBe(ana)
            expect(project).not.toHaveBeenCalled()

            expect(plates.update(10, camera, SIZE, SIZE)).toBe("shown")
            expect(plates.at(100, 70)).toBe(bo)
            expect(bo.style.opacity).toBe("1")
        } finally {
            project.mockRestore()
        }
    })

    it("places a name that arrives after its first measurement, even when the camera is still", () => {
        let resize!: (entries: {target: HTMLElement}[]) => void
        vi.stubGlobal("ResizeObserver", class {
            constructor(callback: typeof resize) { resize = callback }
            observe() {}
            unobserve() {}
            disconnect() {}
        })
        try {
            const plates = createClickPlates(document.createElement("div"), times)
            const {element} = plates.show("ana", facing, 0)
            plates.update(0, camera, SIZE, SIZE)
            expect(plates.at(100, 70)).toBeUndefined()
            written(element)
            resize([{target: element}])
            plates.update(1, camera, SIZE, SIZE)
            expect(plates.at(100, 70)).toBe(element)
            plates.dispose()
        } finally {
            vi.unstubAllGlobals()
        }
    })

    it("moves the hit area with a resize, zoom, and change of view", () => {
        const plates = createClickPlates(document.createElement("div"), times)
        const view = camera.clone()
        const ana = written(plates.show("ana", {x: 0.3, y: 0, z: Math.sqrt(0.91)}, 0).element)
        plates.update(0, view, SIZE, SIZE)
        expect(plates.at(130, 70)).toBe(ana)

        plates.update(1, view, 400, SIZE)
        expect(plates.at(130, 70)).toBeUndefined()
        expect(plates.at(260, 70)).toBe(ana)
        view.zoom = 2
        view.updateProjectionMatrix()
        plates.update(2, view, 400, SIZE)
        expect(plates.at(320, 70)).toBe(ana)

        view.position.z = -5
        view.lookAt(0, 0, 0)
        plates.update(3, view, 400, SIZE)
        expect(plates.at(320, 70)).toBeUndefined()
        expect(ana.style.opacity).toBe("0")
    })

    it("is none once the plate is gone", () => {
        const plates = createClickPlates(document.createElement("div"), times)
        written(plates.show("ana", facing, 0).element)
        plates.update(0, camera, SIZE, SIZE)

        plates.update(10, camera, SIZE, SIZE)

        expect(plates.at(100, 70)).toBeUndefined()
    })
})
