// @vitest-environment jsdom
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, describe, expect, it, vi} from "vitest"
import fr from "../../i18n/locales/fr.json"
import {speak} from "../../i18n/page.ts"
import {ENGLISH_TRANSLATOR, Translator} from "../../i18n/translator.ts"
import VoidBeacon, {VoidHeartTip} from "./VoidBeacon.tsx"

afterEach(cleanup)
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
            expect(screen.getByRole("tooltip").textContent).not.toMatch(/Clear|hit|attack|Drawing energy/i)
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
        expect(tip.textContent).toContain("XP 45%")
        expect(tip.textContent).toContain("81 tiles")
        expect(tip.textContent).toContain("64 tiles needed to earn XP")
        expect(screen.getAllByRole("meter")).toHaveLength(1)
        view.rerender(<VoidHeartTip status={{...status, supplied: 145}}/>)
        expect(tip.textContent).not.toContain("needed")
        view.rerender(<VoidHeartTip status={{...status, level: 5, levelProgress: 0, nextLevelTiles: 0}}/>)
        expect(tip.textContent).toContain("Metastasis")
        expect(tip.textContent).not.toMatch(/Stronger aid|%|XP paused|→/)
    })

    it("explains the five missing tiles without suggesting territory is percent progress", () => {
        const status = {...combat, pressedHeart, hits: 53, energyCapacity: 144, sealedHeart: true,
            level: 4, supplied: 175, nextLevelTiles: 180, levelProgress: 0}
        const view = render(<VoidHeartTip status={status}/>)
        const tip = screen.getByRole("tooltip")
        expect(tip.textContent).toContain("Lv 5 · Metastasis")
        expect(tip.textContent).toContain("175 tiles")
        expect(tip.textContent).toContain("5 tiles needed to earn XP")
        expect(tip.textContent).not.toMatch(/%|paused|Clear|attack/i)
        view.rerender(<VoidHeartTip status={{...status, supplied: 179}}/>)
        expect(tip.textContent).toContain("1 tile needed to earn XP")
        view.rerender(<VoidHeartTip status={{...status, supplied: 180, levelProgress: 5}}/>)
        expect(tip.textContent).toContain("XP 5%")
        expect(tip.textContent).not.toContain("needed")
    })

    it("renders the French mobile case without a tutorial, zero percent or a second gauge", () => {
        speak(new Translator("fr", fr, "fr-FR"))
        const status = {...combat, pressedHeart, hits: 53, energyCapacity: 144, sealedHeart: true,
            level: 4, supplied: 175, nextLevelTiles: 180, levelProgress: 0}
        const view = render(<VoidHeartTip status={status}/>)
        const tip = screen.getByRole("tooltip")
        expect(tip.textContent).toContain("Niv. 5 · Métastase")
        expect(tip.textContent).toContain("Encore 5 cases pour gagner de l’XP")
        expect(tip.textContent).not.toMatch(/%|pause|Libère|Frappe/i)
        expect(screen.getAllByRole("meter")).toHaveLength(1)
        view.rerender(<VoidHeartTip status={{...status, supplied: 179, levelProgress: 45}}/>)
        expect(tip.textContent).toContain("Encore 1 case pour gagner de l’XP")
        expect(tip.textContent).toMatch(/XP 45\s%/)
    })

    it("separates the Canadian heart's credited tiles, neighbours and XP floor", () => {
        speak(new Translator("fr", fr, "fr-FR"))
        const status = {...combat, pressedHeart, hits: 72, energyCapacity: 144, sealedHeart: true,
            level: 1, supplied: 106, creditedElsewhere: 16, nextLevelTiles: 105, levelProgress: 55}
        const view = render(<VoidHeartTip status={status}/>)
        expect(screen.getByText("106 cases")).toBeTruthy()
        expect(screen.getByText("16 cases pour d’autres cœurs")).toBeTruthy()
        expect(screen.getByText("XP dès 105 cases")).toBeTruthy()
        expect(screen.getByText(/XP 55\s%/)).toBeTruthy()
        view.rerender(<VoidHeartTip status={{...status, creditedElsewhere: 0, creditedRemotely: 1, supplied: 104}}/>)
        expect(screen.getByText("Dont 1 case à distance")).toBeTruthy()
        expect(screen.getByText("Encore 1 case pour gagner de l’XP")).toBeTruthy()
        expect(screen.queryByText(/autres cœurs/)).toBeNull()
        expect(screen.getByText(/XP 55\s%/)).toBeTruthy()
    })

    it("distinguishes a selected parent, a committed arrival and the global wait in French", () => {
        speak(new Translator("fr", fr, "fr-FR"))
        const status = {...combat, pressedHeart, hits: 111, energyCapacity: 144, sealedHeart: true,
            level: 5, supplied: 188, seedMinimum: 182, seeding: true}
        const view = render(<VoidHeartTip status={status}/>)
        const tip = screen.getByRole("tooltip")
        expect(tip.textContent).toContain("Min. 182")
        expect(tip.textContent).toContain("En charge · encore 33 d’énergie")
        expect(tip.textContent).not.toMatch(/XP|prévu|%|essai/)
        const transit = {...status, hits: 144, arrivalBeats: 18}
        view.rerender(<VoidHeartTip status={transit}/>)
        expect(tip.textContent).toContain("Nouveau foyer prévu dans 27 s")
        view.rerender(<VoidHeartTip status={{...transit, arrivalBeats: 5, migrating: true}}/>)
        expect(tip.textContent).toContain("Nouveau foyer prévu dans 8 s")
        view.rerender(<VoidHeartTip status={{...transit, arrivalBeats: 1, seedHeld: true}}/>)
        expect(tip.textContent).toContain("Métastase en attente")
        expect(tip.textContent).not.toMatch(/prévu|dans/)
        view.rerender(<VoidHeartTip status={{...status, seeding: false, seedWait: 120}}/>)
        expect(tip.textContent).toContain("Nouvel essai possible dans 180 s")
        expect(tip.textContent).not.toMatch(/prévu|En charge/)
        view.rerender(<VoidHeartTip status={{...status, seeding: false, supplied: 181}}/>)
        expect(tip.textContent).toContain("Encore 1 case pour essaimer")
        expect(tip.textContent).not.toMatch(/XP|%/)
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
