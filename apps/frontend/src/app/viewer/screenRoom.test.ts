// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {screenRoomOf} from "./screenRoom.ts"

const root = () => document.documentElement.style

afterEach(() => {
    for (const property of ["--menu-right", "--sheet-right", "--status-bottom", "--dock-drawn-height"]) root().removeProperty(property)
})

describe("screenRoomOf", () => {
    it("is the whole canvas when nothing is drawn over it", () => {
        expect(screenRoomOf({width: 1280, height: 800}, 0)).toEqual({left: 0, top: 0, right: 1280, bottom: 800})
    })

    it("keeps clear of the desktop menu, the status bar and the dock", () => {
        root().setProperty("--menu-right", "540px")
        root().setProperty("--status-bottom", "64px")
        root().setProperty("--dock-drawn-height", "88px")
        expect(screenRoomOf({width: 1280, height: 800}, 0)).toEqual({left: 540, top: 64, right: 1280, bottom: 696})
    })

    it("keeps clear of a sideways sheet and of a sheet at the bottom, whichever covers more", () => {
        root().setProperty("--sheet-right", "461px")
        root().setProperty("--dock-drawn-height", "60px")
        expect(screenRoomOf({width: 844, height: 390}, 0).left).toBe(461)
        expect(screenRoomOf({width: 390, height: 844}, 0.6).bottom).toBeCloseTo(337.6)
    })
})
