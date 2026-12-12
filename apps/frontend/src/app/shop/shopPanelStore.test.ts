import {afterEach, describe, expect, it} from "vitest"
import {useCoins} from "../coins/coinsStore.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {openShopDoor, useShopPanel} from "./shopPanelStore.ts"

afterEach(() => {
    useCoins.setState(useCoins.getInitialState(), true)
    useFlagForm.setState(useFlagForm.getInitialState(), true)
    useShopPanel.setState(useShopPanel.getInitialState(), true)
})

describe("the Shop door", () => {
    it("opens a signed-in player's shop on flag time, in coins and in euros", () => {
        useCoins.setState({balance: 40})

        openShopDoor()

        expect(useShopPanel.getState()).toMatchObject({shown: true, tab: "flagTime"})
        expect(useFlagForm.getState().shown).toBe(false)
    })

    it("lets a guest browse before signing in", () => {
        openShopDoor()

        expect(useShopPanel.getState()).toMatchObject({shown: true, tab: "flagTime"})
        expect(useFlagForm.getState().shown).toBe(false)
    })
})
