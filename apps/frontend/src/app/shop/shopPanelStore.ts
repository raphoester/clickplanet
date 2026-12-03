import {create} from "zustand"
import {useCoins} from "../coins/coinsStore.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"

export type ShopTab = "items" | "flagTime"

type ShopPanelStore = {
    shown: boolean
    // The tab it opens on.
    tab: ShopTab
    show: (tab: ShopTab) => void
    close: () => void
}

export const useShopPanel = create<ShopPanelStore>()((set) => ({
    shown: false,
    tab: "items",
    show: (tab) => set({shown: true, tab}),
    close: () => set({shown: false}),
}))

// The Shop door: a signed-in player's shop opens on flag time, priced in coins and in euros. A guest, which has no
// coins, gets its flags' place, which asks it to sign in.
export function openShopDoor(): void {
    if (useCoins.getState().balance === undefined) {
        useFlagForm.getState().openShop()
        return
    }
    useShopPanel.getState().show("flagTime")
}
