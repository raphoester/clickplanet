// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {freeArea} from "./freeArea.ts"

type Rect = {left: number, top: number, right: number, bottom: number}

function panel(rect: Rect): HTMLElement {
    const element = document.createElement("div")
    element.className = "panel"
    element.getBoundingClientRect = () => ({...rect, x: rect.left, y: rect.top, width: rect.right - rect.left, height: rect.bottom - rect.top, toJSON: () => rect})
    document.body.append(element)
    return element
}

function screenOf(width: number, height: number, panels: HTMLElement[]) {
    Object.assign(window, {innerWidth: width, innerHeight: height})
    document.elementFromPoint = (x: number, y: number) => panels.find((element) => {
        const box = element.getBoundingClientRect()
        return x >= box.left && x < box.right && y >= box.top && y < box.bottom
    }) ?? null
}

describe("freeArea", () => {
    afterEach(() => document.body.replaceChildren())

    it("stops above a bar stacked on the bottom bar", () => {
        const tabs = panel({left: 0, top: 564, right: 360, bottom: 640})
        const clicks = panel({left: 8, top: 474, right: 352, bottom: 552})
        const top = panel({left: 8, top: 8, right: 352, bottom: 70})
        screenOf(360, 640, [tabs, clicks, top])

        expect(freeArea(document.createElement("div"))).toEqual({left: 8, top: 78, right: 352, bottom: 466})
    })

    it("leaves a panel off the edge alone", () => {
        const tabs = panel({left: 0, top: 564, right: 360, bottom: 640})
        const card = panel({left: 8, top: 380, right: 352, bottom: 480})
        screenOf(360, 640, [tabs, card])

        expect(freeArea(document.createElement("div")).bottom).toBe(556)
    })
})
