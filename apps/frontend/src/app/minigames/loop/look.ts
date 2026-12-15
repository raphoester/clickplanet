import {arrowColoursOf, coloursOf, type Colour} from "@clickplanet/globe/domain/flagColors.ts"
import {regionOf} from "@clickplanet/globe/atlas.ts"
import {ATLAS_URL} from "@flag-atlas/atlasAsset.ts"


let atlas: Promise<HTMLImageElement> | undefined

export function loadAtlas(): Promise<HTMLImageElement> {
    atlas ??= new Promise((resolve, reject) => {
        const image = new Image()
        image.onload = () => resolve(image)
        image.onerror = () => reject(new Error(`${ATLAS_URL} did not load`))
        image.src = ATLAS_URL
    })
    return atlas
}

export function coloursFor(image: HTMLImageElement, codes: string[]): string[] {
    const canvas = document.createElement("canvas")
    const context = canvas.getContext("2d", {willReadFrequently: true})!
    const of = (code: string): Colour[] => {
        const region = regionOf(code)
        canvas.width = region.width
        canvas.height = region.height
        context.drawImage(image, region.x, region.y, region.width, region.height, 0, 0, region.width, region.height)
        return coloursOf(context.getImageData(0, 0, region.width, region.height).data)
    }
    const chosen = arrowColoursOf(codes, of)
    return codes.map((code) => {
        context.fillStyle = chosen.get(code) ?? "#FFC93C"
        return String(context.fillStyle)
    })
}
