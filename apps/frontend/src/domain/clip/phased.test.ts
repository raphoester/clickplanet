import {describe, expect, it} from "vitest"
import {Point} from "./geometry.ts"
import {arrowsAt, inPhaseAt, onScreen, phasedCameraOf, spokenOf} from "./phased.ts"
import {Phase} from "./phases.ts"

const at = (angle: number): Point => ({x: Math.sin(angle), y: 0, z: Math.cos(angle)})

const phaseAt = (angle: number, leader: string): Phase => ({
    since: 0, until: 1, leader, took: 10, tookFrom: {}, countries: {}, lost: 0, others: {}, first: 0, last: 0,
    thrusts: [{lanes: [{from: at(angle - 0.04), to: at(angle)}], reach: [0, 1]}], won: [],
})

const lines = [{text: "One.", from: 0, to: 2}, {text: "Two.", from: 2.3, to: 4}, {text: "Three.", from: 4.3, to: 7}]

describe("when each phase is said", () => {
    it("joins the lines of a phase", () => {
        expect(spokenOf(lines, [0, 0, 1], 2)).toEqual([{phase: 0, from: 0.4, to: 4.4}, {phase: 1, from: 4.7, to: 7.4}])
    })

    it("refuses a line for each phase that is not told in order", () => {
        expect(() => spokenOf(lines, [1, 0, 1], 2)).toThrow("in order")
        expect(() => spokenOf(lines, [0, 1, 2], 2)).toThrow("phase 3, of 2")
        expect(() => spokenOf(lines, [0, 1], 2)).toThrow("each of the voice's 3 lines")
    })

    it("waits at a phase's start before its first word and holds its end until the next", () => {
        const spoken = spokenOf(lines, [0, 0, 1], 2)

        expect(inPhaseAt(spoken, 0)).toEqual({phase: 0, share: 0})
        expect(inPhaseAt(spoken, 2.4).share).toBeCloseTo(0.5)
        expect(inPhaseAt(spoken, 4.5)).toEqual({phase: 0, share: 1})
        expect(inPhaseAt(spoken, 9)).toEqual({phase: 1, share: 1})
    })
})

describe("the camera of a report in phases", () => {
    const phases = [phaseAt(0, "tr"), phaseAt(1, "it")]
    const spoken = spokenOf(lines, [0, 0, 1], 2)
    const camera = phasedCameraOf(phases, spoken, () => [], {direction: at(0.5), zoom: 1.5}, 6, 0.5625)

    it("is on each phase while it is said, and closes in", () => {
        expect(camera(1).direction.x).toBeCloseTo(0, 1)
        expect(camera(6).direction.x).toBeCloseTo(Math.sin(1), 1)
        expect(camera(4.3).zoom).toBeGreaterThan(camera(0.4).zoom)
    })

    it("pulls back out to the whole front after the last word", () => {
        expect(camera(9).zoom).toBeCloseTo(1.5)
        expect(camera(9).direction.x).toBeCloseTo(Math.sin(0.5))
    })
})

describe("the arrows of a phase", () => {
    const phases = [phaseAt(0, "tr")]
    const spoken = spokenOf([{text: "One.", from: 0, to: 4}], [0], 1)
    const shot = {direction: at(0), zoom: 2}

    it("grows with the replay the way the push went, and ends on its last takes", () => {
        const [grown] = arrowsAt(phases, spoken, 3, 1, shot, 0.5625)

        expect(grown.path.at(-1)!.x).toBeCloseTo(0.5)
        expect(grown.path[0].x).toBeLessThan(0.5)
        expect(arrowsAt(phases, spoken, 3, 0.2, shot, 0.5625)[0].path.at(-1)!.x).toBeLessThan(0.5)
    })

    it("draws a push's lanes side by side, growing together, in the leader's name", () => {
        const lanes = [{from: at(-0.1), to: at(0)}, {from: {x: Math.sin(-0.1), y: 0.05, z: Math.cos(-0.1)}, to: {x: 0, y: 0.05, z: 1}}]
        const wide = [{...phaseAt(0, "tr"), thrusts: [{lanes, reach: [0, 10]}]}]

        const drawn = arrowsAt(wide, spoken, 3, 5, shot, 0.5625)
        expect(drawn.map(({leader}) => leader)).toEqual(["tr", "tr"])
        expect(drawn[0].path.at(-1)!.x).toBeCloseTo(drawn[1].path.at(-1)!.x, 1)
        expect(drawn[0].path.at(-1)!.x).toBeLessThan(0.5)
    })

    it("is not there before the push's first take", () => {
        expect(arrowsAt(phases, spoken, 1, -1, shot, 0.5625)).toEqual([])
    })

    it("is gone once its phase is said", () => {
        expect(arrowsAt(phases, spoken, 5, 1, shot, 0.5625)).toEqual([])
    })
})

describe("a point on the screen", () => {
    it("is in the middle where the camera looks, and right of it to the east", () => {
        const shot = {direction: at(0), zoom: 1}

        expect(onScreen(at(0), shot, 0.5625)).toEqual({x: 0.5, y: 0.5})
        expect(onScreen(at(0.1), shot, 0.5625).x).toBeGreaterThan(0.5)
        expect(onScreen({x: 0, y: 0.1, z: 1}, shot, 0.5625).y).toBeLessThan(0.5)
    })
})
