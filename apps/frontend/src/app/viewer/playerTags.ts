import * as THREE from "three"
import {createClickPlates, type PlatePoint} from "@clickplanet/globe/clickPlates.ts"

// A tag stays about 10 seconds after its player's last click: whole, then fading out.
const SHOWN_SECONDS = 8
const FADE_SECONDS = 2

// A tag drawn in its element: the flag changes when its player clicks for another one.
export type PlayerTagDrawing = {
    flag(countryId: string): void
    erase(): void
}

// What the page gives the globe to draw a player's tag with: the globe knows no name, no title and no setting.
export type PlayerTagWriter = {
    // Draws the account's tag, with the flag it clicked for, in the element.
    write(element: HTMLElement, accountId: string, countryId: string): PlayerTagDrawing
    // The page's own account, which gets no tag: its player knows where it clicked.
    own(): string | undefined
    // The player's setting: off shows no tag.
    on(): boolean
}

export type PlayerTags = {
    // The account clicked at the point for the flag: its tag moves there, wears that flag and stays whole again.
    show(accountId: string, countryId: string, point: PlatePoint, seconds: number): void
    // width and height: the canvas's, in CSS pixels. True only while a tag in sight fades: the next frame is another
    // opacity. A tag that is whole asks for no frame.
    update(seconds: number, camera: THREE.OrthographicCamera, width: number, height: number): boolean
    dispose(): void
}

// One tag per player, over the point it clicked last, on the plates both games draw: it moves when the player clicks
// again and fades about 10 seconds after its last click.
export function createPlayerTags(container: HTMLElement, writer: PlayerTagWriter): PlayerTags {
    const drawings = new Map<HTMLElement, PlayerTagDrawing>()
    const plates = createClickPlates(container, {shownSeconds: SHOWN_SECONDS, fadeSeconds: FADE_SECONDS}, (element) => {
        drawings.get(element)?.erase()
        drawings.delete(element)
    })

    return {
        show(accountId, countryId, point, seconds) {
            if (accountId === "" || accountId === writer.own() || !writer.on()) return
            const {element, fresh} = plates.show(accountId, point, seconds)
            if (!fresh) {
                drawings.get(element)?.flag(countryId)
                return
            }
            element.classList.add("player-tag")
            drawings.set(element, writer.write(element, accountId, countryId))
        },

        update(seconds, camera, width, height) {
            if (!writer.on()) {
                plates.clear()
                return false
            }
            return plates.update(seconds, camera, width, height) === "fading"
        },

        dispose() {
            plates.dispose()
        },
    }
}
