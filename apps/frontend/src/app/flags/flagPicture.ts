import {Colour, coloursOf} from "../../domain/clip/flagColors.ts"
import {flagCatalog} from "./flagsStore.ts"

// A flag as one image file: a sold flag's own picture, a built one's SVG.
export function flagPictureUrl(code: string): string {
    return flagCatalog().pictureOf(code)?.url ?? `/static/countries/svg/${code}.svg`
}

// The colours of a flag's picture, the most first, none when it cannot be read.
export async function flagPictureColours(code: string): Promise<Colour[]> {
    const picture = new Image()
    picture.crossOrigin = "anonymous"
    picture.src = flagPictureUrl(code)
    try {
        await picture.decode()
        const canvas = document.createElement("canvas")
        canvas.width = 60
        canvas.height = 40
        const context = canvas.getContext("2d", {willReadFrequently: true})!
        context.drawImage(picture, 0, 0, canvas.width, canvas.height)
        return coloursOf(context.getImageData(0, 0, canvas.width, canvas.height).data)
    } catch {
        return []
    }
}
