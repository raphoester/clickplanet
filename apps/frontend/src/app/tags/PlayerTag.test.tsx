// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import {useBadges} from "../badges/badgesStore.ts"
import {useNameplates} from "../nameplates/nameplatesStore.ts"
import {NameColor} from "../../backends/player.ts"
import PlayerTag from "./PlayerTag.tsx"

const WARLORD = {id: "warlord", name: "Warlord", rank: {trackId: "conquest", trackName: "Conquest", number: 3, count: 5}}

afterEach(() => {
    cleanup()
    useNameplates.setState({nameplates: {}})
    useBadges.setState({badges: {}})
})

describe("a player's tag", () => {
    it("draws the flag clicked for, the title worn and the name, as the chat does", () => {
        useNameplates.setState({nameplates: {"account-ana": {name: "Ana", color: NameColor.PINK, admin: false, guest: false}}})
        useBadges.setState({badges: {"account-ana": {streak: 4, wornTitle: WARLORD}}})

        const {container} = render(<PlayerTag accountId="account-ana" countryId="fr"/>)

        expect(container.querySelector(".player-tag-flag .country-flag")).not.toBeNull()
        expect(screen.getByText("Ana").tagName).toBe("BDI")
        expect(screen.getByRole("img", {name: "Warlord"})).toBeDefined()
    })

    it("draws a guest's name alone", () => {
        useNameplates.setState({nameplates: {"account-g": {name: "guest_91aa3d", color: NameColor.UNSPECIFIED, admin: false, guest: true}}})

        render(<PlayerTag accountId="account-g" countryId="fr"/>)

        expect(screen.getByText("guest_91aa3d")).toBeDefined()
        expect(screen.queryByRole("img")).toBeNull()
    })

    it("draws nothing until the name is read, and nothing for an account nobody can name", () => {
        useNameplates.setState({nameplates: {"account-gone": null}})

        const {container} = render(<><PlayerTag accountId="account-unread" countryId="fr"/><PlayerTag accountId="account-gone" countryId="fr"/></>)

        expect(container.textContent).toBe("")
        expect(container.childElementCount).toBe(0)
    })
})

