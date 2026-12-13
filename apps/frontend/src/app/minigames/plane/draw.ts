import {ATLAS_URL} from "@flag-atlas/atlasAsset.ts"

export const INK = "#05070D"
export const GOLD = "#FFC93C"
export const LOSS = "#FF6B5B"
export const CREAM = "#FFF7E6"
export const IDENTITY = ["#3A6BFF", "#FF8A1F", "#3BD16F", "#B06BFF"]

let atlasReady: Promise<HTMLImageElement> | undefined

export function loadAtlas(): Promise<HTMLImageElement> {
    atlasReady ??= new Promise((resolve, reject) => {
        const image = new Image()
        image.onload = () => resolve(image)
        image.onerror = reject
        image.src = ATLAS_URL
    })
    return atlasReady
}

export type Floater = {x: number, y: number, at: number, until: number, count: number, sign: 1 | -1, colour: string}
