// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import * as THREE from "three"
import {createPlayerTags, type PlayerTagWriter} from "./playerTags.ts"

function cameraOn(direction: THREE.Vector3) {
    const camera = new THREE.OrthographicCamera(-1, 1, 1, -1, 0.1, 10)
    camera.position.copy(direction).setLength(3)
    camera.lookAt(0, 0, 0)
    camera.updateProjectionMatrix()
    camera.updateMatrixWorld()
    return camera
}

const facing = new THREE.Vector3(0, 0, 1)
const east = new THREE.Vector3(0.5, 0, Math.sqrt(0.75))
const behind = new THREE.Vector3(0, 0, -1)

// A writer that writes the account's id in its tag, and keeps what it took out, each flag it was told and each card
// opened.
function writing(settings: {own?: string, on: boolean} = {on: true}) {
    const erased: string[] = []
    const flags: string[] = []
    const opened: string[] = []
    const writer: PlayerTagWriter = {
        write(element, accountId, countryId) {
            element.textContent = accountId
            flags.push(countryId)
            return {
                flag: (countryId) => flags.push(countryId),
                open: () => opened.push(accountId),
                erase: () => erased.push(accountId),
            }
        },
        own: () => settings.own,
        on: () => settings.on,
    }
    return {writer, erased, flags, opened, settings}
}

describe("the players' tags", () => {
    const camera = cameraOn(facing)
    let container: HTMLElement

    beforeEach(() => {
        container = document.createElement("div")
        // jsdom lays nothing out: every tag written is 60 by 20.
        vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockImplementation(function (this: HTMLElement) {
            return this.textContent === "" ? 0 : 60
        })
        vi.spyOn(HTMLElement.prototype, "offsetHeight", "get").mockReturnValue(20)
    })

    afterEach(() => vi.restoreAllMocks())

    const shown = () => [...container.querySelectorAll<HTMLElement>(".player-tag")]
        .filter((tag) => tag.style.opacity !== "0").map((tag) => tag.textContent)

    it("show one tag per player, over the point it clicked last", () => {
        const tags = createPlayerTags(container, writing().writer)

        tags.show("ana", "fr", facing, 0)
        tags.show("kiran", "fr", east, 0)
        tags.update(0.1, camera, 400, 400)
        expect(shown()).toEqual(["ana", "kiran"])
        const at = container.querySelector<HTMLElement>(".player-tag")!.style.transform

        tags.show("ana", "fr", new THREE.Vector3(-0.5, 0, Math.sqrt(0.75)), 1)
        tags.update(1.1, camera, 400, 400)

        expect(container.querySelectorAll(".player-tag")).toHaveLength(2)
        expect(container.querySelector<HTMLElement>(".player-tag")!.style.transform).not.toBe(at)
    })

    it("keeps both names and their original hit areas when two decorations would touch", () => {
        const tags = createPlayerTags(container, writing().writer)
        const compact = () => [...container.querySelectorAll(".click-plate--compact")].map(tag => tag.textContent)
        tags.show("ana", "fr", facing, 0)
        tags.show("kiran", "fr", east, 0)
        tags.update(0, camera, 400, 400)
        expect(shown()).toEqual(["ana", "kiran"])
        // The class is already right if either or both cosmetics arrive after projection.
        expect(compact()).toEqual(["ana", "kiran"])
        expect(tags.covers({x: 229, y: 170})).toBe(true)
        expect(tags.covers({x: 250, y: 170})).toBe(false)
        expect(tags.covers({x: 271, y: 170})).toBe(true)

        tags.update(1, camera, 800, 400)
        expect(compact()).toEqual([])
        // A hidden tag contributes no paint and takes no room from the winner.
        tags.show("kiran", "fr", facing, 2)
        tags.update(2, camera, 800, 400)
        expect(shown()).toEqual(["ana"])
        expect(compact()).toEqual([])
    })

    it("restores trim when the neighboring tag expires and folds it at the canvas edge", () => {
        const tags = createPlayerTags(container, writing().writer)
        tags.show("ana", "fr", facing, 0)
        tags.show("kiran", "fr", new THREE.Vector3(0, .15, Math.sqrt(1 - .15 ** 2)), 3)
        tags.update(9, camera, 400, 400)
        expect(shown()).toEqual(["ana", "kiran"])
        expect(container.querySelectorAll(".click-plate--compact")).toHaveLength(2)
        tags.update(10, camera, 400, 400)
        expect(container.querySelector(".click-plate--compact")).toBeNull()
        tags.update(11, camera, 400, 100)
        expect(container.querySelector(".click-plate--compact")?.textContent).toBe("kiran")
    })

    it("stay whole 8 seconds, fade for 2, and are taken out", () => {
        const {writer, erased} = writing()
        const tags = createPlayerTags(container, writer)
        tags.show("ana", "fr", facing, 0)

        expect(tags.update(7.9, camera, 400, 400)).toBe(false)
        expect(container.querySelector<HTMLElement>(".player-tag")!.style.opacity).toBe("1")
        expect(tags.update(9, camera, 400, 400)).toBe(true)
        expect(Number(container.querySelector<HTMLElement>(".player-tag")!.style.opacity)).toBeCloseTo(0.5)
        expect(tags.update(10.1, camera, 400, 400)).toBe(false)

        expect(container.querySelector(".player-tag")).toBeNull()
        expect(erased).toEqual(["ana"])
    })

    it("are whole again when their player clicks again", () => {
        const tags = createPlayerTags(container, writing().writer)
        tags.show("ana", "fr", facing, 0)
        tags.update(9, camera, 400, 400)

        tags.show("ana", "fr", east, 9.5)

        expect(tags.update(9.6, camera, 400, 400)).toBe(false)
        expect(container.querySelector<HTMLElement>(".player-tag")!.style.opacity).toBe("1")
    })

    it("wear the flag of their player's last click", () => {
        const {writer, flags} = writing()
        const tags = createPlayerTags(container, writer)

        tags.show("ana", "fr", facing, 0)
        tags.show("ana", "de", east, 1)

        expect(flags).toEqual(["fr", "de"])
        expect(container.querySelectorAll(".player-tag")).toHaveLength(1)
    })

    it("give the page's own account no tag, nor a click that names nobody", () => {
        const tags = createPlayerTags(container, writing({own: "you", on: true}).writer)

        tags.show("you", "fr", facing, 0)
        tags.show("", "fr", facing, 0)
        tags.update(0.1, camera, 400, 400)

        expect(container.querySelector(".player-tag")).toBeNull()
    })

    it("show nothing with the setting off, and take the tags out when it is turned off", () => {
        const {writer, erased, settings} = writing()
        const tags = createPlayerTags(container, writer)
        tags.show("ana", "fr", facing, 0)
        tags.update(0.1, camera, 400, 400)

        settings.on = false
        expect(tags.update(0.2, camera, 400, 400)).toBe(false)
        tags.show("kiran", "fr", east, 0.3)

        expect(container.querySelector(".player-tag")).toBeNull()
        expect(erased).toEqual(["ana"])
    })

    it("hide a tag behind the globe, a tag with nothing written yet, and a tag that would cover an older one", () => {
        const {writer} = writing()
        const tags = createPlayerTags(container, {...writer, write: (element, accountId) => {
            if (accountId !== "unread") element.textContent = accountId
            return {flag: () => {}, open: () => {}, erase: () => {}}
        }})

        tags.show("ana", "fr", facing, 0)
        tags.show("far", "fr", behind, 0)
        tags.show("unread", "fr", east, 0)
        tags.show("kiran", "fr", new THREE.Vector3(0.01, 0, 1).normalize(), 0)
        tags.update(0.1, camera, 400, 400)

        expect(shown()).toEqual(["ana"])
    })

    it("ask for no frame while every tag fading is out of sight", () => {
        const tags = createPlayerTags(container, writing().writer)
        tags.show("far", "fr", behind, 0)

        expect(tags.update(9, camera, 400, 400)).toBe(false)
    })
})

// On a 400 px canvas the point facing the camera is its middle: a tag over it spans 170 to 230 across and 164 to 184
// down, its foot 16 px over the point.
describe("a click on a tag", () => {
    const camera = cameraOn(facing)
    const onAna = {x: 200, y: 175}
    let container: HTMLElement

    beforeEach(() => {
        container = document.createElement("div")
        vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockImplementation(function (this: HTMLElement) {
            return this.textContent === "" ? 0 : 60
        })
        vi.spyOn(HTMLElement.prototype, "offsetHeight", "get").mockReturnValue(20)
    })

    afterEach(() => vi.restoreAllMocks())

    const pointed = () => [...container.querySelectorAll(".player-tag--pointed")].map((tag) => tag.textContent)

    it("opens the card of its player, and nothing off the tags", () => {
        const {writer, opened} = writing()
        const tags = createPlayerTags(container, writer)
        tags.show("ana", "fr", facing, 0)
        tags.update(0.1, camera, 400, 400)

        expect(tags.open({x: 20, y: 20})).toBe(false)
        expect(tags.open(onAna)).toBe(true)

        expect(opened).toEqual(["ana"])
    })

    it("is the tag's only while it shows", () => {
        const tags = createPlayerTags(container, writing().writer)
        tags.show("ana", "fr", facing, 0)
        expect(tags.covers(onAna)).toBe(false)

        tags.update(0.1, camera, 400, 400)
        expect(tags.covers(onAna)).toBe(true)

        tags.update(10.1, camera, 400, 400)
        expect(tags.covers(onAna)).toBe(false)
    })

    it("is never a hidden tag's: behind the globe, or held back by an older one", () => {
        const {writer, opened} = writing()
        const tags = createPlayerTags(container, writer)
        tags.show("far", "fr", behind, 0)
        tags.show("ana", "fr", facing, 0)
        tags.show("kiran", "fr", new THREE.Vector3(0.05, 0, 1).normalize(), 0)
        tags.update(0.1, camera, 400, 400)

        tags.open(onAna)
        expect(tags.open({x: 235, y: 175})).toBe(false)

        expect(opened).toEqual(["ana"])
    })

    it("lights the tag under the mouse, and the hand on the globe, until the mouse leaves it", () => {
        const tags = createPlayerTags(container, writing().writer)
        tags.show("ana", "fr", facing, 0)
        tags.show("kiran", "fr", east, 0)

        tags.update(0.1, camera, 400, 400, onAna)
        expect(pointed()).toEqual(["ana"])
        expect(container.classList.contains("player-tags--pointed")).toBe(true)

        tags.update(0.2, camera, 400, 400, {x: 20, y: 20})
        expect(pointed()).toEqual([])
        expect(container.classList.contains("player-tags--pointed")).toBe(false)

        tags.update(0.3, camera, 400, 400, onAna)
        tags.update(0.4, camera, 400, 400)
        expect(pointed()).toEqual([])
        expect(container.classList.contains("player-tags--pointed")).toBe(false)
    })

    it("lights a tag that comes under a still mouse, and none once it is gone", () => {
        const tags = createPlayerTags(container, writing().writer)
        tags.show("ana", "fr", east, 0)
        tags.update(0.1, camera, 400, 400, onAna)
        expect(pointed()).toEqual([])

        tags.show("ana", "fr", facing, 1)
        tags.update(1.1, camera, 400, 400, onAna)
        expect(pointed()).toEqual(["ana"])

        tags.update(11.1, camera, 400, 400, onAna)
        expect(container.classList.contains("player-tags--pointed")).toBe(false)
    })

    it("lights nothing once the setting is turned off", () => {
        const {writer, settings} = writing()
        const tags = createPlayerTags(container, writer)
        tags.show("ana", "fr", facing, 0)
        tags.update(0.1, camera, 400, 400, onAna)

        settings.on = false
        tags.update(0.2, camera, 400, 400, onAna)

        expect(container.classList.contains("player-tags--pointed")).toBe(false)
        expect(tags.covers(onAna)).toBe(false)
    })
})
