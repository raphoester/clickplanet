import * as THREE from "three"
import {ClickStreak, shownStreak, STREAK_BREAK_MS, streakGrowth} from "../../domain/clickStreak.ts"
import {flagPictureColours} from "../flags/flagPicture.ts"
import {translator} from "../../i18n/page.ts"
import {offScreen} from "./bonusPointer.ts"
import "./clickJuice.css"

// More than this at once and the oldest goes first: a fast thumb makes no pile.
const MAX_PUFFS = 4

const PARTICLES = 10

// Gone after its animation; the timer is for a page that runs none (a hidden tab).
const PUFF_MS = 500

// A flag's first colours, the most first: a stripe of white or black only when the flag has it among its three.
const PUFF_COLOURS = 3

// How far a particle flies, in CSS pixels.
const NEAREST = 16

const FARTHEST = 34

const BUMP_MS = 180

export type ClickJuice = {
    // A take the page counted: a puff in the flag's colours at the tile, and the streak above it. The streak it makes, for
    // the click's pitch.
    take(position: THREE.Vector3, camera: THREE.Camera, flag: string): number
    // The puffs and the streak stay on their tile while the globe turns, and hide behind it.
    update(camera: THREE.Camera): void
    // A refused click breaks the streak.
    break(): void
    dispose(): void
}

export function createClickJuice(container: HTMLElement, reducedMotion: () => boolean, now = () => performance.now()): ClickJuice {
    const streak = new ClickStreak(now)
    const puffs: {element: HTMLElement, position: THREE.Vector3}[] = []
    const projected = new THREE.Vector3()
    const facing = new THREE.Vector3()
    const colours = new Map<string, readonly string[]>()
    let counter: {outer: HTMLElement, count: HTMLElement, position: THREE.Vector3} | undefined
    let breaking: ReturnType<typeof setTimeout> | undefined

    const coloursOf = (flag: string): readonly string[] => {
        const known = colours.get(flag)
        if (known) return known
        colours.set(flag, [])
        flagPictureColours(flag).then((read) => {
            colours.set(flag, read.slice(0, PUFF_COLOURS).map(({r, g, b}) => `rgb(${r.toFixed(0)} ${g.toFixed(0)} ${b.toFixed(0)})`))
        })
        return []
    }

    const remove = (puff: HTMLElement) => {
        puff.remove()
        const index = puffs.findIndex(({element}) => element === puff)
        if (index >= 0) puffs.splice(index, 1)
    }

    // Where a point of the globe is on the screen, or hidden when it is off the screen or on the far side.
    const place = (element: HTMLElement, position: THREE.Vector3, camera: THREE.Camera) => {
        const ndc = projected.copy(position).project(camera)
        const hidden = offScreen(ndc) || position.dot(camera.getWorldDirection(facing)) > 0
        element.style.visibility = hidden ? "hidden" : ""
        element.style.left = `${((ndc.x * 0.5 + 0.5) * 100).toFixed(3)}%`
        element.style.top = `${((-ndc.y * 0.5 + 0.5) * 100).toFixed(3)}%`
    }

    const puff = (position: THREE.Vector3, camera: THREE.Camera, flag: string) => {
        if (offScreen(projected.copy(position).project(camera))) return
        if (puffs.length >= MAX_PUFFS) remove(puffs[0].element)

        const shades = coloursOf(flag)
        const puff = document.createElement("div")
        puff.className = "click-puff"
        puff.setAttribute("aria-hidden", "true")
        place(puff, position, camera)
        const turn = Math.random() * Math.PI * 2
        for (let i = 0; i < PARTICLES; i++) {
            const particle = document.createElement("span")
            particle.className = "click-puff-particle"
            const angle = turn + (i / PARTICLES) * Math.PI * 2 + (Math.random() - 0.5) * 0.5
            const distance = NEAREST + Math.random() * (FARTHEST - NEAREST)
            particle.style.setProperty("--dx", `${(Math.cos(angle) * distance).toFixed(1)}px`)
            particle.style.setProperty("--dy", `${(Math.sin(angle) * distance).toFixed(1)}px`)
            if (shades.length > 0) particle.style.setProperty("--puff-colour", shades[i % shades.length])
            puff.append(particle)
        }
        puff.lastElementChild?.addEventListener("animationend", () => remove(puff), {once: true})
        setTimeout(() => remove(puff), PUFF_MS)
        container.append(puff)
        puffs.push({element: puff, position: position.clone()})
    }

    const fade = () => counter?.outer.classList.add("click-streak--gone")

    const show = (count: number, position: THREE.Vector3, camera: THREE.Camera) => {
        if (!counter) {
            const outer = document.createElement("div")
            outer.className = "click-streak click-streak--gone"
            outer.setAttribute("aria-hidden", "true")
            const inner = document.createElement("span")
            inner.className = "click-streak-count"
            outer.append(inner)
            container.append(outer)
            counter = {outer, count: inner, position: new THREE.Vector3()}
        }
        const {outer, count: shown} = counter
        counter.position.copy(position)
        place(outer, position, camera)
        outer.classList.remove("click-streak--gone")
        shown.textContent = translator().number(count)
        const growth = streakGrowth(count)
        shown.style.transform = `scale(${growth})`
        if (!reducedMotion()) {
            shown.animate([{transform: `scale(${growth * 1.4})`}, {transform: `scale(${growth})`}], {
                duration: BUMP_MS,
                easing: "cubic-bezier(0.34, 1.56, 0.64, 1)",
            })
        }
    }

    return {
        take(position, camera, flag) {
            const count = streak.take()
            if (!reducedMotion()) puff(position, camera, flag)
            if (shownStreak(count)) show(count, position, camera)
            clearTimeout(breaking)
            breaking = setTimeout(fade, STREAK_BREAK_MS)
            return count
        },

        update(camera) {
            for (const {element, position} of puffs) place(element, position, camera)
            if (counter) place(counter.outer, counter.position, camera)
        },

        break() {
            streak.break()
            clearTimeout(breaking)
            fade()
        },

        dispose() {
            clearTimeout(breaking)
            for (const {element} of [...puffs]) remove(element)
            counter?.outer.remove()
            counter = undefined
        },
    }
}
