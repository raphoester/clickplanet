// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {NameColor} from "../../backends/player.ts"
import {useNameplates} from "../nameplates/nameplatesStore.ts"
import {usePlayerCard} from "../players/playerCardStore.ts"
import {playerTagWriter} from "./playerTagWriter.tsx"

afterEach(() => {
    useNameplates.setState({nameplates: {}})
    usePlayerCard.setState({player: undefined})
})

describe("a click on a player's tag", () => {
    it("opens its player's card, on the flag the tag wears", () => {
        useNameplates.setState({nameplates: {"account-ana": {name: "Ana", color: NameColor.PINK, admin: false, guest: false}}})
        const tag = playerTagWriter(() => undefined).write(document.createElement("div"), "account-ana", "fr")
        tag.flag("de")

        tag.open()

        expect(usePlayerCard.getState().player).toEqual({
            accountId: "account-ana", countryCode: "de", name: "Ana", color: NameColor.PINK, admin: false, guest: false,
        })
        tag.erase()
    })

    it("opens no card for an account nobody can name", () => {
        useNameplates.setState({nameplates: {"account-gone": null}})
        const tag = playerTagWriter(() => undefined).write(document.createElement("div"), "account-gone", "fr")

        tag.open()

        expect(usePlayerCard.getState().player).toBeUndefined()
        tag.erase()
    })
})
