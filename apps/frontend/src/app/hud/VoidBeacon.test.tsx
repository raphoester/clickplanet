// @vitest-environment jsdom
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, describe, expect, it, vi} from "vitest"
import VoidBeacon, {VoidHeartTip} from "./VoidBeacon.tsx"

afterEach(cleanup)

const combat = {area: 438, hearts: 5, remainingBeats: 0, paused: false}
const pressedHeart = {spot: 44, point: {x: 400, y: 380}, touch: true}

describe("Void locator", () => {
    it("keeps the shortcut in the standings separate from the heart tip", () => {
        const go = vi.fn()
        render(<VoidBeacon go={go} status={combat}/>)
        fireEvent.click(screen.getByRole("button", {name: /Find the Void.*438.*5/}))
        expect(go).toHaveBeenCalledOnce()
        expect(screen.queryByRole("tooltip")).toBeNull()
    })
})

describe("heart inspection", () => {
    it("leaves the HUD empty between presses and during ordinary combat", () => {
        const view = render(<VoidHeartTip status={combat}/>)
        expect(view.container.childElementCount).toBe(0)
        view.rerender(<VoidHeartTip status={{...combat, hits: 2}}/>)
        expect(screen.queryByRole("tooltip")).toBeNull()
    })

    it("follows the pressed heart through protection and hits, then disappears", () => {
        const status = {...combat, pressedHeart, hits: 14, energyCapacity: 36, sealedHeart: true}
        const view = render(<VoidHeartTip status={{...status, remainingBeats: 10}}/>)
        const meter = screen.getByRole("meter", {name: "Energy"})
        expect(meter.getAttribute("aria-valuenow")).toBe("14")
        expect(meter.getAttribute("aria-valuemax")).toBe("36")
        expect(screen.getByText("Eruption · 15s")).toBeTruthy()
        expect(screen.getByText("14 / 36")).toBeTruthy()
        expect(screen.getByRole("tooltip").textContent).not.toMatch(/Armor|HP|Hits left/)
        view.rerender(<VoidHeartTip status={{...status, paused: true}}/>)
        expect(screen.getByText("Paused")).toBeTruthy()
        view.rerender(<VoidHeartTip status={{...status, hits: 13}}/>)
        expect(screen.getByText("Clear the tiles touching the heart")).toBeTruthy()
        expect(screen.getByText("13 / 36")).toBeTruthy()
        view.rerender(<VoidHeartTip status={{...status, hits: 104, energyCapacity: 144, contracting: true}}/>)
        expect(screen.getByText("104 / 144")).toBeTruthy()
        expect(screen.getByText("Drawing energy from outer tiles")).toBeTruthy()
        view.rerender(<VoidHeartTip status={{...status, hits: 104, energyCapacity: 144, migrating: true}}/>)
        expect(screen.getByText("Hit the heart or its two inner rings to stop the spore")).toBeTruthy()
        expect(screen.queryByText(/75 tiles/)).toBeNull()
        view.rerender(<VoidHeartTip status={{...status, supplied: 75, budding: true, aided: true}}/>)
        expect(screen.getByText("75 tiles")).toBeTruthy()
        expect(screen.getByText("At full energy, a bud forms on the marked tile")).toBeTruthy()
        expect(screen.getByText("Receiving energy from other hearts")).toBeTruthy()
        view.rerender(<VoidHeartTip status={{...status, seeding: true}}/>)
        expect(screen.getByText("Saving energy with other hearts for a new colony")).toBeTruthy()
        expect(screen.queryByText("Receiving energy from other hearts")).toBeNull()
        expect(screen.getAllByRole("meter")).toHaveLength(1)
        for (const hits of [144, 103, 99, 36, 12, 1]) {
            view.rerender(<VoidHeartTip status={{...status, sealedHeart: false, contracting: true, hits, energyCapacity: 144}}/>)
            expect(screen.getByText(`${hits} / 144`)).toBeTruthy()
            expect(meter.getAttribute("aria-valuenow")).toBe(String(hits))
            expect(meter.getAttribute("aria-valuemax")).toBe("144")
            expect(screen.getByText("Each hit drains 1 energy")).toBeTruthy()
            expect(screen.queryByText("Clear the tiles touching the heart")).toBeNull()
        }
        view.rerender(<VoidHeartTip status={{...status, hits: 0}}/>)
        expect(screen.queryByRole("tooltip")).toBeNull()
        view.rerender(<VoidHeartTip status={combat}/>)
        expect(screen.queryByRole("tooltip")).toBeNull()
    })

    it("shows one earned ability, the next and a local shortage, with energy as the only meter", () => {
        const status = {...combat, pressedHeart, hits: 110, energyCapacity: 144, sealedHeart: true,
            level: 3, supplied: 81, nextLevelTiles: 145, levelProgress: 45}
        const view = render(<VoidHeartTip status={status}/>)
        const tip = screen.getByRole("tooltip")
        expect(tip.textContent).toContain("Lv 3")
        expect(tip.textContent).toContain("Sea bridges")
        expect(tip.textContent).toContain("Stronger aid")
        expect(tip.textContent).toContain("45%")
        expect(tip.textContent).toContain("81 / 145 tiles")
        expect(tip.textContent).toContain("XP paused")
        expect(screen.getAllByRole("meter")).toHaveLength(1)
        view.rerender(<VoidHeartTip status={{...status, supplied: 145}}/>)
        expect(tip.textContent).not.toContain("XP paused")
        view.rerender(<VoidHeartTip status={{...status, level: 5, levelProgress: 0, nextLevelTiles: 0}}/>)
        expect(tip.textContent).toContain("Metastasis")
        expect(tip.textContent).not.toMatch(/Stronger aid|%|XP paused|→/)
    })

    it("keeps a touch tip above the finger and flips a mouse tip at the edge", () => {
        vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValue(new DOMRect(0, 0, 140, 50))
        const view = render(<VoidHeartTip status={{...combat, pressedHeart, hits: 3, energyCapacity: 36}}/>)
        const tip = screen.getByRole("tooltip")
        expect([tip.style.left, tip.style.top]).toEqual(["330px", "282px"])
        const mouse = {...pressedHeart, touch: false, point: {x: window.innerWidth - 5, y: 212}}
        view.rerender(<VoidHeartTip status={{...combat, pressedHeart: mouse, hits: 3, energyCapacity: 36}}/>)
        expect([tip.style.left, tip.style.top]).toEqual([`${window.innerWidth - 161}px`, "228px"])
        vi.restoreAllMocks()
    })
})
