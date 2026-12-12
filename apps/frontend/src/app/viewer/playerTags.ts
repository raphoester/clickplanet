import * as THREE from "three"
import {createClickPlates, type PlatePoint} from "@clickplanet/globe/clickPlates.ts"

// A tag stays about 10 seconds after its player's last click: whole, then fading out.
const SHOWN_SECONDS = 8
const FADE_SECONDS = 2

// Space for the wings and crest in PlayerTag.css, including the minimum art size on a very short name.
// Check every visible pair even before their cosmetics arrive. Equipping never moves a hit box or hides a name.
const TRIM_OVERFLOW = {x: 36, y: 12}

// A tag drawn in its element: the flag changes when its player clicks for another one.
export type PlayerTagDrawing = {
    flag(countryId: string): void
    // The player clicked the tag: the page opens the card of the tag's player.
    open(): void
    erase(): void
}

// A point of the canvas, in CSS pixels.
export type TagPoint = {x: number, y: number}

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
    // width and height: the canvas's, in CSS pixels. mouse: where the mouse is on the canvas while a click on a tag
    // would open its card; the tag under it is lit. True only while a tag in sight fades: the next frame is another
    // opacity. A tag that is whole asks for no frame.
    update(seconds: number, camera: THREE.OrthographicCamera, width: number, height: number, mouse?: TagPoint): boolean
    // True where a tag shows: a tap, a hold or a hover there is the tag's, not the tile's under it.
    covers(at: TagPoint): boolean
    // The tag at the point opens its player's card. False where no tag shows.
    open(at: TagPoint): boolean
    dispose(): void
}

// One tag per player, over the point it clicked last, on the plates both games draw: it moves when the player clicks
// again and fades about 10 seconds after its last click. A click on it opens its player's card.
export function createPlayerTags(container: HTMLElement, writer: PlayerTagWriter): PlayerTags {
    const drawings = new Map<HTMLElement, PlayerTagDrawing>()
    const plates = createClickPlates(container, {shownSeconds: SHOWN_SECONDS, fadeSeconds: FADE_SECONDS}, (element) => {
        drawings.get(element)?.erase()
        drawings.delete(element)
    }, TRIM_OVERFLOW)

    // The tag under the mouse is lit, and the hand shows on the globe's box: the plates take no pointer.
    let lit: HTMLElement | undefined
    const light = (element: HTMLElement | undefined) => {
        if (element === lit) return
        lit?.classList.remove("player-tag--pointed")
        element?.classList.add("player-tag--pointed")
        container.classList.toggle("player-tags--pointed", element !== undefined)
        lit = element
    }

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

        update(seconds, camera, width, height, mouse) {
            if (!writer.on()) {
                plates.clear()
                light(undefined)
                return false
            }
            const fading = plates.update(seconds, camera, width, height) === "fading"
            // After the plates moved: a tag that slid under a still mouse is lit too.
            light(mouse && plates.at(mouse.x, mouse.y))
            return fading
        },

        covers(at) {
            return plates.at(at.x, at.y) !== undefined
        },

        open(at) {
            const element = plates.at(at.x, at.y)
            if (!element) return false
            drawings.get(element)?.open()
            return true
        },

        dispose() {
            light(undefined)
            plates.dispose()
        },
    }
}
