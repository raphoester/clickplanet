// @vitest-environment jsdom
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, describe, expect, it, vi} from "vitest"
import fr from "../../i18n/locales/fr.json"
import {speak} from "../../i18n/page.ts"
import {ENGLISH_TRANSLATOR, Translator} from "../../i18n/translator.ts"
import VoidBeacon, {VoidHeartTip} from "./VoidBeacon.tsx"

afterEach(cleanup)
afterEach(() => vi.useRealTimers())
afterEach(() => speak(ENGLISH_TRANSLATOR))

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
        expect(screen.getByRole("tooltip").textContent).not.toMatch(/Clear|hit|attack/i)
        expect(screen.getByText("13 / 36")).toBeTruthy()
        view.rerender(<VoidHeartTip status={{...status, hits: 104, energyCapacity: 144, contracting: true}}/>)
        expect(screen.getByText("104 / 144")).toBeTruthy()
        expect(screen.getByText("Drawing energy from outer tiles")).toBeTruthy()
        view.rerender(<VoidHeartTip status={{...status, hits: 104, energyCapacity: 144, migrating: true}}/>)
        expect(screen.getByText("Spore in flight")).toBeTruthy()
        expect(screen.queryByText(/75 tiles/)).toBeNull()
        view.rerender(<VoidHeartTip status={{...status, supplied: 75, budding: true, aid: {from: 6, remote: false}}}/>)
        expect(screen.getByText("75 tiles")).toBeTruthy()
        expect(screen.getByRole("tooltip").textContent).not.toMatch(/bud|heart|\+/i)
        view.rerender(<VoidHeartTip status={{...status, seeding: true}}/>)
        expect(screen.getByText("Saving energy with other hearts for a new colony")).toBeTruthy()
        expect(screen.queryByText(/Lv 4 heart/)).toBeNull()
        expect(screen.getAllByRole("meter")).toHaveLength(1)
        for (const hits of [144, 103, 99, 36, 12, 1]) {
            view.rerender(<VoidHeartTip status={{...status, sealedHeart: false, contracting: true, hits, energyCapacity: 144}}/>)
            expect(screen.getByText(`${hits} / 144`)).toBeTruthy()
            expect(meter.getAttribute("aria-valuenow")).toBe(String(hits))
            expect(meter.getAttribute("aria-valuemax")).toBe("144")
            expect(screen.getByRole("tooltip").textContent).not.toMatch(/Clear|hit|attack|Drawing energy/i)
        }
        view.rerender(<VoidHeartTip status={{...status, hits: 0}}/>)
        expect(screen.queryByRole("tooltip")).toBeNull()
        view.rerender(<VoidHeartTip status={combat}/>)
        expect(screen.queryByRole("tooltip")).toBeNull()
    })

    it("shows two goals leading to the real next ability, separate from energy", () => {
        const status = {...combat, pressedHeart, hits: 110, energyCapacity: 144, sealedHeart: true,
            level: 3, supplied: 81, nextLevelTiles: 145, nextLevelBeats: 42, levelProgress: 45}
        const view = render(<VoidHeartTip status={status}/>)
        const tip = screen.getByRole("tooltip")
        expect(tip.textContent).toContain("Lv 3")
        expect(tip.textContent).toContain("Bridges water")
        const tiles = screen.getByRole("meter", {name: "Tiles to hold"})
        expect(tiles.getAttribute("aria-valuenow")).toBe("81")
        expect(tiles.getAttribute("aria-valuemax")).toBe("145")
        const progress = screen.getByRole("progressbar", {name: "Level 4 · Gives more energy"})
        expect(progress.getAttribute("aria-valuenow")).toBe("45")
        expect(progress.getAttribute("aria-valuetext")).toContain("Needs 64 tiles more to reach 145")
        expect(screen.getByRole("timer").textContent).toBe("01:03")
        expect(screen.getByRole("meter", {name: "Energy"}).getAttribute("aria-valuenow")).toBe("110")
        view.rerender(<VoidHeartTip status={{...status, hits: 1, supplied: 145}}/>)
        expect(progress.getAttribute("aria-valuetext")).toContain("In 1m 03s if this heart keeps at least 145 tiles.")
        view.rerender(<VoidHeartTip status={{...status, level: 5, levelProgress: 0, nextLevelTiles: 0}}/>)
        expect(tip.textContent).toContain("Starts distant colonies")
        expect(screen.queryByRole("progressbar")).toBeNull()
        expect(screen.queryByRole("timer")).toBeNull()
        expect(tip.textContent).not.toMatch(/Gives more energy|%|XP|hold/i)
    })

    it("never invents a time for old data or completes locally when the stream stalls", () => {
        vi.useFakeTimers()
        const status = {...combat, pressedHeart, hits: 53, energyCapacity: 144, sealedHeart: true,
            level: 4, supplied: 175, nextLevelTiles: 180, levelProgress: 0}
        const view = render(<VoidHeartTip status={status}/>)
        const bar = screen.getByRole("progressbar")
        expect(bar.getAttribute("aria-valuenow")).toBe("0")
        expect(bar.hasAttribute("aria-valuetext")).toBe(false)
        expect(screen.queryByRole("timer")).toBeNull()
        const growing = {...status, supplied: 180, nextLevelBeats: 1, levelProgress: 99}
        view.rerender(<VoidHeartTip status={growing}/>)
        expect(screen.getByRole("timer").textContent).toBe("00:02")
        act(() => vi.advanceTimersByTime(9000))
        expect(screen.getByRole("timer").textContent).toBe("00:01")
        expect(bar.getAttribute("aria-valuenow")).toBe("99")
        view.rerender(<VoidHeartTip status={{...growing, supplied: 179}}/>)
        expect(bar.getAttribute("aria-valuetext")).toBe("Needs 1 tile more to reach 180, then hold for 2s.")
        view.rerender(<VoidHeartTip status={{...growing, levelHeld: true}}/>)
        act(() => vi.advanceTimersByTime(9000))
        expect(screen.getByRole("timer").textContent).toBe("00:02")
        expect(bar.getAttribute("aria-valuetext")).toBe("Hold at least 180 tiles for 2s of active play.")
    })

    it("checks territory, starts the French timer and retains the time earned after a cut", () => {
        vi.useFakeTimers()
        speak(new Translator("fr", fr, "fr-FR"))
        const status = {...combat, pressedHeart, hits: 54, energyCapacity: 144, sealedHeart: true,
            level: 4, supplied: 177, nextLevelTiles: 180, nextLevelBeats: 150, levelProgress: 10,
            aid: {from: 23, remote: false}, budding: true}
        const view = render(<VoidHeartTip status={status}/>)
        const tip = screen.getByRole("tooltip")
        expect(screen.getByRole("meter", {name: "Énergie"}).textContent).toBe("54")
        expect(tip.textContent).not.toContain("144")
        expect(tip.textContent).toContain("177 / 180")
        const tiles = screen.getByRole("meter", {name: "Cases à garder"})
        const bar = screen.getByRole("progressbar", {name: "Niveau 5 · Fonde un foyer ailleurs"})
        expect(bar.getAttribute("aria-valuenow")).toBe("10")
        expect(bar.getAttribute("aria-valuetext")).toContain("Encore 3 cases pour atteindre 180")
        expect(tip.textContent).not.toMatch(/XP|%|\+|bourgeon|pause|reçu|relié|il manque|pendant/i)
        act(() => vi.advanceTimersByTime(6200))
        expect(screen.getByRole("timer").textContent).toBe("03:45")
        expect(tiles.parentElement?.classList.contains("complete")).toBe(false)
        view.rerender(<VoidHeartTip status={{...status, supplied: 180, aid: {from: 8, remote: true}}}/>)
        expect(tiles.parentElement?.classList.contains("complete")).toBe(true)
        act(() => vi.advanceTimersByTime(1000))
        expect(screen.getByRole("timer").textContent).toBe("03:44")
        view.rerender(<VoidHeartTip status={{...status, supplied: 195, nextLevelBeats: 149}}/>)
        expect(tip.textContent).toContain("195 / 180")
        expect(tiles.getAttribute("aria-valuenow")).toBe("180")
        expect(tiles.getAttribute("aria-valuetext")).toBe("195 cases")
        expect(tiles.firstElementChild?.getAttribute("style")).toContain("100%")
        act(() => vi.advanceTimersByTime(500))
        expect(screen.getByRole("timer").textContent).toBe("03:43")
        view.rerender(<VoidHeartTip status={{...status, supplied: 179, hits: 144, nextLevelBeats: 148, levelProgress: 11}}/>)
        act(() => vi.advanceTimersByTime(9000))
        expect(screen.getByRole("timer").textContent).toBe("03:42")
        expect(bar.getAttribute("aria-valuenow")).toBe("11")
        expect(tiles.parentElement?.classList.contains("complete")).toBe(false)
    })

    it("uses a single charge meter leading directly to the reward, then shows only the confirmed journey", () => {
        speak(new Translator("fr", fr, "fr-FR"))
        const status = {...combat, pressedHeart, hits: 54, energyCapacity: 144, sealedHeart: true,
            level: 5, supplied: 123, seedMinimum: 37, seeding: true, colonyTiles: 37, journeyBeats: 18}
        const view = render(<VoidHeartTip status={status}/>)
        const tip = screen.getByRole("tooltip")
        expect(tip.textContent).toContain("123 cases")
        const goal = screen.getByRole("group", {name: "Nouveau foyer"})
        const meter = screen.getByRole("meter", {name: "Énergie"})
        expect(goal.contains(meter)).toBe(true)
        expect(screen.getAllByRole("meter")).toHaveLength(1)
        expect(meter.getAttribute("aria-valuenow")).toBe("54")
        expect(meter.getAttribute("aria-valuemax")).toBe("144")
        expect(meter.getAttribute("aria-valuetext")).toContain("90")
        expect(meter.firstElementChild?.getAttribute("style")).toContain("37.5%")
        expect(goal.textContent).toContain("54 / 144")
        expect(goal.textContent).toContain("Niv. 1 · 37 cases")
        expect(goal.querySelector("canvas")).toBeTruthy()
        expect(tip.textContent).not.toMatch(/XP|prévu|%|essai|encore|reçu|énergie de/i)
        const transit = {...status, hits: 144, arrivalBeats: 18}
        view.rerender(<VoidHeartTip status={transit}/>)
        expect(meter.parentElement?.classList.contains("complete")).toBe(true)
        expect(screen.getByRole("timer").textContent).toBe("00:27")
        const flight = screen.getByRole("progressbar", {name: "Arrivée"})
        expect(flight.getAttribute("aria-valuenow")).toBe("0")
        view.rerender(<VoidHeartTip status={{...transit, arrivalBeats: 9, colonyTiles: 19}}/>)
        expect(flight.getAttribute("aria-valuenow")).toBe("50")
        expect(tip.textContent).toContain("Niv. 1 · 19 cases")
        expect(screen.getByRole("timer").textContent).toBe("00:14")
        const group = {...transit, colonyTiles: 190, movingHearts: 10}
        view.rerender(<VoidHeartTip status={group}/>)
        expect(tip.textContent).toContain("190 cases")
        expect(tip.textContent).not.toContain("Niv. 1")
        expect(screen.getByRole("img", {name: "10 × Cœur"}).textContent).toBe("10")
        view.rerender(<VoidHeartTip status={{...group, level: 2, hits: 40, supplied: 30, nextLevelTiles: 115}}/>)
        expect(tip.textContent).toContain("Niv. 2")
        expect(tip.textContent).toContain("190 cases")
        expect(tip.textContent).not.toMatch(/144|115|30 \/ 37/)
        expect(screen.getByRole("timer").textContent).toBe("00:27")
        expect(screen.getByRole("meter").textContent).toContain("40")
        view.rerender(<VoidHeartTip status={{...group, landed: true, seeding: false, arrivalBeats: undefined}}/>)
        expect(screen.getByRole("status").textContent).toContain("Foyer créé")
        expect(screen.getByRole("img", {name: "10 × Cœur"})).toBeTruthy()
        view.rerender(<VoidHeartTip status={{...transit, colonyTiles: 95, movingHearts: 5}}/>)
        expect(tip.textContent).toContain("95 cases")
        expect(screen.getByRole("img", {name: "5 × Cœur"}).textContent).toBe("5")
        view.rerender(<VoidHeartTip status={{...transit, arrivalBeats: 1, seedHeld: true}}/>)
        expect(screen.getByRole("progressbar", {name: "Arrivée"}).parentElement?.classList.contains("waiting")).toBe(true)
        expect(tip.querySelector(".void-moving-hearts")).toBeNull()
        view.rerender(<VoidHeartTip status={{...status, hits: 72, seeding: false, landed: true, seedWait: 60}}/>)
        expect(tip.textContent).toContain("Foyer créé")
        expect(tip.textContent).toContain("Niv. 1 · 37 cases")
        expect(tip.textContent).toContain("72")
        expect(screen.getByRole("status").querySelector(".void-reward.landed")).toBeTruthy()
        expect(tip.querySelector(".void-track")).toBeNull()
        expect(screen.queryByRole("timer")).toBeNull()
        view.rerender(<VoidHeartTip status={{...status, hits: 144, seeding: false, seedWait: 60}}/>)
        expect(tip.textContent).toContain("Prochain essai")
        expect(screen.getByRole("timer").textContent).toBe("01:30")
        expect(screen.queryByRole("progressbar")).toBeNull()
        expect(tip.textContent).not.toContain("Arrivée")
        view.rerender(<VoidHeartTip status={{...status, seeding: false, supplied: 36, otherSeeding: true, arrivalBeats: 4}}/>)
        expect(tip.textContent).toContain("36 / 37")
        expect(screen.queryByRole("timer")).toBeNull()
        expect(tip.textContent).not.toMatch(/XP|%|autre|arrivée/i)
        view.rerender(<VoidHeartTip status={{...status, seeding: false, seedWait: 40, seedBlock: "cover"}}/>)
        expect(tip.textContent).toContain("Deux anneaux de Void complets requis")
        expect(tip.textContent).not.toContain("Prochain essai")
    })

    it("switches from a compact balance to a single life gauge only when the heart is exposed", () => {
        speak(new Translator("fr", fr, "fr-FR"))
        const status = {...combat, pressedHeart, hits: 30, energyCapacity: 36, level: 1, supplied: 63,
            nextLevelTiles: 75, nextLevelBeats: 20, levelProgress: 25, sealedHeart: true}
        const view = render(<VoidHeartTip status={status}/>)
        const tip = screen.getByRole("tooltip")
        expect(tip.textContent).not.toContain("36")
        expect(screen.getByRole("meter", {name: "Énergie"}).textContent).toBe("30")
        expect(screen.getByRole("timer").textContent).toBe("00:30")
        for (const [level, capacity] of [[1, 36], [4, 144], [5, 144]]) {
            view.rerender(<VoidHeartTip status={{...status, sealedHeart: false, level, supplied: 1,
                seedMinimum: level === 5 ? 37 : undefined, energyCapacity: capacity}}/>)
            expect(tip.textContent).toContain("À découvert")
            expect(tip.textContent).toContain(`30 / ${capacity}`)
            expect(tip.textContent).not.toMatch(/Nouveau foyer|Cases à garder/)
            expect(screen.getAllByRole("meter")).toHaveLength(1)
            expect(screen.queryByRole("timer")).toBeNull()
        }
        view.rerender(<VoidHeartTip status={status}/>)
        expect(tip.textContent).not.toContain("À découvert")
        expect(screen.getByRole("timer").textContent).toBe("00:30")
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
