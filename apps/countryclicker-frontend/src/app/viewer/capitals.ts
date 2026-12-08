import type {Capitals} from "@clickplanet/globe/capitals.ts"

// The board's capitals file is read by the shared globe's reader: tile wire id to flag.
export {type Capitals, loadCapitals} from "@clickplanet/globe/capitals.ts"

// The capital's tile of a flag, if the board has one.
export function capitalOf(capitals: Capitals, flag: string): number | undefined {
    for (const [tile, code] of capitals) if (code === flag) return tile
    return undefined
}
