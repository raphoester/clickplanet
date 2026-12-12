import type {CSSProperties, ReactNode} from "react"

export type CollectionPlayer = {
    displayName: string
    nameStyle?: CSSProperties
    flag: ReactNode
    earnedTitle?: ReactNode
}

export type CollectionOffer = {
    productId: string
    itemIds: readonly string[]
    amount: number
    currency: string
    season?: string
    endsAt?: number
}

export type CollectionOrder = {
    offer: CollectionOffer
    state: "awaiting-payment" | "confirmed" | "refunded" | "failed" | "expired"
    resumable?: boolean
}

export type CollectionArt = {
    itemId: string
    size: "showcase" | "tag" | "thumbnail"
    player: CollectionPlayer
}

export type CollectionProps = {
    state: "loading" | "error" | "guest" | "ready"
    signInUnavailable?: boolean
    player: CollectionPlayer
    catalog: readonly CollectionOffer[]
    selectedProductId?: string
    // A public item in a set, or a piece still owned after its sale ends.
    initialItemId?: string
    initialInventory?: boolean
    ownedItemIds: readonly string[]
    equippedItemIds: readonly string[]
    orders?: readonly CollectionOrder[]
    busy?: boolean
    renderArt: (art: CollectionArt) => ReactNode
    mapBackdrop?: ReactNode
    onSelect: (productId: string) => void
    onPreview?: (itemId: string) => void
    onIntent?: (productId: string) => void
    onSignIn: (productId?: string) => void
    onBuy: (request: {productId: string, startsNow: true}) => void
    onEquip: (itemId: string) => void
    onUnequip: (itemId: string) => void
    onRetry: () => void
}
