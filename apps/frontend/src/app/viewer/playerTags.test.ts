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

// A writer that writes the account's id in its tag, and keeps what it took out and each flag it was told.
function writing(settings: {own?: string, on: boolean} = {on: true}) {
    const erased: string[] = []
    const flags: string[] = []
    const writer: PlayerTagWriter = {
        write(element, accountId, countryId) {
            element.textContent = accountId
            flags.push(countryId)
            return {flag: (countryId) => flags.push(countryId), erase: () => erased.push(accountId)}
        },
        own: () => settings.own,
        on: () => settings.on,
    }
    return {writer, erased, flags, settings}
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
            return {flag: () => {}, erase: () => {}}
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
