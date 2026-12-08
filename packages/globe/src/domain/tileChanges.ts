// A tile's change of flag, as the globe draws it.
export type OwnerChange = {
    tile: number
    country: string | undefined
}

// A tile's change of shields, and what it held before.
export type ShieldChange = {
    tile: number
    shields: number
    was: number
}
