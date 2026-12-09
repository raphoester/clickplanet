import {type Colour, coloursOf} from "./domain/flagColors.ts"

// Where a flag is in a picture that holds more than it: its sprite in an atlas, in the picture's pixels.
export type PictureRegion = {x: number, y: number, width: number, height: number}

// The colours of a flag's picture, the most first, none when it cannot be read. With a region, the colours of that part
// of the picture alone.
export async function pictureColours(url: string, region?: PictureRegion): Promise<Colour[]> {
    const picture = new Image()
    picture.crossOrigin = "anonymous"
    picture.src = url
    try {
        await picture.decode()
        const canvas = document.createElement("canvas")
        canvas.width = 60
        canvas.height = 40
        const context = canvas.getContext("2d", {willReadFrequently: true})!
        if (region === undefined) context.drawImage(picture, 0, 0, canvas.width, canvas.height)
        else context.drawImage(picture, region.x, region.y, region.width, region.height, 0, 0, canvas.width, canvas.height)
        return coloursOf(context.getImageData(0, 0, canvas.width, canvas.height).data)
    } catch {
        return []
    }
}
