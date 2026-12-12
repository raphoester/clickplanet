import {useShallow} from "zustand/react/shallow"
import {canonicalFrameId} from "../../domain/cosmetics.ts"
import type {ShopEntry} from "../shop/journey.ts"
import {useShopPanel} from "../shop/shopPanelStore.ts"
import {knownItem} from "./collection/catalog.ts"
import {type CosmeticsStore, useCosmetics} from "./cosmeticsStore.ts"
import {available} from "./offers.ts"

export type DiscoveryEntry = Extract<ShopEntry, "tag" | "profile" | "chat" | "country" | "season" | "collection">

function destination(store: CosmeticsStore, id?: string) {
    if (!id) return
    const itemId = canonicalFrameId(id)
    if (!knownItem(itemId)) return
    const offer = store.offers.find(value => value.items.some(item => canonicalFrameId(item.itemId) === itemId) && available(value))
    if (offer) return {productId: offer.productId, itemId}
    if (store.collection === "ready" && store.owned.some(item => item.itemId === itemId)) return {itemId}
}

export function useDiscoverable(itemId?: string): boolean {
    return useCosmetics(state => !!destination(state, itemId))
}

export function useDiscoverableItems(ids: readonly string[]): string[] {
    return useCosmetics(useShallow(state => ids.filter(id => destination(state, id))))
}

// Recheck availability on tap. The last season may have ended while a player's card was open.
export function discover(itemId: string, entry: DiscoveryEntry): boolean {
    const store = useCosmetics.getState()
    const to = destination(store, itemId)
    if (!to) return false
    store.select(to.productId, to.itemId)
    useShopPanel.getState().show("collection", entry)
    return true
}
