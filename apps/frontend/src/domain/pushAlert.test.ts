import {describe, expect, it} from "vitest"
import {alertPath, attackAlertOf, pushOpenedOf, withoutPushOpened} from "./pushAlert.ts"

const page = (path: string) => new URL(path, "https://clickplanet.lol")

describe("attackAlertOf", () => {
    it("reads the alerts module's payload", () => {
        expect(attackAlertOf({kind: "attack", send: "0193", victim: "ie", attacker: "gb", tiles: 240, ground: "us", lat: 40.42, lon: -100, zoom: 3}))
            .toEqual({send: "0193", victim: "ie", attacker: "gb", tiles: 240, ground: "us", view: {lat: 40.42, lon: -100, zoom: 3}})
    })

    it("reads an attack with no place", () => {
        expect(attackAlertOf({kind: "attack", send: "0193", victim: "ie", attacker: "gb", tiles: 240, ground: ""}))
            .toEqual({send: "0193", victim: "ie", attacker: "gb", tiles: 240, ground: ""})
    })

    it("ignores a kind it does not know, and a payload that is not an attack's", () => {
        for (const payload of [null, "attack", {kind: "battle", send: "1"}, {kind: "attack", victim: "ie"},
            {kind: "attack", send: "1", victim: "ie", attacker: "gb", tiles: "240"}]) {
            expect(attackAlertOf(payload)).toBeUndefined()
        }
    })
})

describe("the alert's address", () => {
    it("opens the game at the attack, with the send", () => {
        const path = alertPath({send: "0193", victim: "ie", attacker: "gb", tiles: 240, ground: "us", view: {lat: 40.42, lon: -100, zoom: 3}})

        expect(path).toBe("/play?lat=40.42&lon=-100&zoom=3&push=0193")
        expect(pushOpenedOf(page(path))).toBe("0193")
    })

    it("opens the game where it is with no place", () => {
        expect(alertPath({send: "0193", victim: "ie", attacker: "gb", tiles: 240, ground: ""})).toBe("/play?push=0193")
    })

    it("reads no send from a page opened otherwise", () => {
        expect(pushOpenedOf(page("/play"))).toBeUndefined()
        expect(pushOpenedOf(page("/play?push="))).toBeUndefined()
    })

    it("leaves the address with the other params and no send", () => {
        expect(withoutPushOpened(page("/play?lat=1&lon=2&zoom=3&push=0193&gfx=halo#top")).href)
            .toBe("https://clickplanet.lol/play?lat=1&lon=2&zoom=3&gfx=halo#top")
    })
})
