import * as THREE from "three"
import {ClickStreak, shownStreak, STREAK_BREAK_MS, streakGrowth} from "./domain/clickStreak.ts"
import type {Colour} from "./domain/flagColors.ts"
import {offScreen} from "./offScreen.ts"
import "./clickJuice.css"

// More than this at once and the oldest goes first: a fast thumb makes no pile.
const MAX_PUFFS = 4

type Burst = {
    particles: number
    // How far a particle flies, in CSS pixels.
    nearest: number
    farthest: number
    // Gone after its animation; the timer is for a page that runs none (a hidden tab).
    lasts: number
    className: string
}

const PUFF: Burst = {particles: 10, nearest: 16, farthest: 34, lasts: 500, className: "click-puff"}

// A shield struck: the same puff in steel.
const SPARKS: Burst = {...PUFF, className: "click-puff click-puff--steel"}

// The last shield broken: more pieces, flying farther.
const SHATTER: Burst = {particles: 16, nearest: 26, farthest: 64, lasts: 700, className: "click-puff click-puff--steel click-puff--shatter"}

const STEEL = ["var(--shield)", "var(--shield-light)"]

// A flag's first colours, the most first: a stripe of white or black only when the flag has it among its three.
const PUFF_COLOURS = 3

const BUMP_MS = 180

export type ClickJuice = {
    // A take the page counted: a puff in the flag's colours at the tile, and the streak above it. The streak it makes, for
    // the click's pitch.
    take(position: THREE.Vector3, camera: THREE.Camera, flag: string): number
    // A click on a shield counts in the streak as a take does, with a puff in steel; the last shield breaks in more
    // pieces.
    hit(position: THREE.Vector3, camera: THREE.Camera, last: boolean): number
    // The puffs and the streak stay on their tile while the globe turns, and hide behind it.
    update(camera: THREE.Camera): void
    // A refused click breaks the streak.
    break(): void
    dispose(): void
}

// What the game hands in: its flags' colours (the most first, none when a flag cannot be read) and how it writes a
// count.
export type ClickJuiceOptions = {
    reducedMotion: () => boolean
    colours: (flag: string) => Promise<readonly Colour[]>
    number: (count: number) => string
    // Replace the particles of a take for up to 500 ms. Return nothing for the ordinary flag puff.
    takeEffect?: (streak: number) => Element | undefined
    now?: () => number
}

export function createClickJuice(container: HTMLElement, {reducedMotion, colours: read, number, takeEffect, now = () => performance.now()}: ClickJuiceOptions): ClickJuice {
    const streak = new ClickStreak(now)
    const puffs: {element: HTMLElement, position: THREE.Vector3, timer: ReturnType<typeof setTimeout>}[] = []
    const projected = new THREE.Vector3()
    const facing = new THREE.Vector3()
    const colours = new Map<string, readonly string[]>()
    let counter: {outer: HTMLElement, count: HTMLElement, position: THREE.Vector3} | undefined
    let breaking: ReturnType<typeof setTimeout> | undefined

    const coloursOf = (flag: string): readonly string[] => {
        const known = colours.get(flag)
        if (known) return known
        colours.set(flag, [])
        void read(flag).then((found) => {
            colours.set(flag, found.slice(0, PUFF_COLOURS).map(({r, g, b}) => `rgb(${r.toFixed(0)} ${g.toFixed(0)} ${b.toFixed(0)})`))
        })
        return []
    }

    const remove = (puff: HTMLElement) => {
        puff.remove()
        const index = puffs.findIndex(({element}) => element === puff)
        if (index >= 0) {
            clearTimeout(puffs[index].timer)
            puffs.splice(index, 1)
        }
    }

    // Where a point of the globe is on the screen, or hidden when it is off the screen or on the far side.
    const place = (element: HTMLElement, position: THREE.Vector3, camera: THREE.Camera) => {
        const ndc = projected.copy(position).project(camera)
        const hidden = offScreen(ndc) || position.dot(camera.getWorldDirection(facing)) > 0
        element.style.visibility = hidden ? "hidden" : ""
        element.style.left = `${((ndc.x * 0.5 + 0.5) * 100).toFixed(3)}%`
        element.style.top = `${((-ndc.y * 0.5 + 0.5) * 100).toFixed(3)}%`
    }

    const particles = (puff: HTMLElement, shades: readonly string[], burst: Burst) => {
        const turn = Math.random() * Math.PI * 2
        for (let i = 0; i < burst.particles; i++) {
            const particle = document.createElement("span")
            particle.className = "click-puff-particle"
            const angle = turn + (i / burst.particles) * Math.PI * 2 + (Math.random() - 0.5) * 0.5
            const distance = burst.nearest + Math.random() * (burst.farthest - burst.nearest)
            particle.style.setProperty("--dx", `${(Math.cos(angle) * distance).toFixed(1)}px`)
            particle.style.setProperty("--dy", `${(Math.sin(angle) * distance).toFixed(1)}px`)
            if (shades.length > 0) particle.style.setProperty("--puff-colour", shades[i % shades.length])
            puff.append(particle)
        }
    }

    const puff = (position: THREE.Vector3, camera: THREE.Camera, burst: Burst, count: number, flag?: string) => {
        if (offScreen(projected.copy(position).project(camera))) return
        if (puffs.length >= MAX_PUFFS) remove(puffs[0].element)

        const puff = document.createElement("div")
        puff.className = burst.className
        puff.setAttribute("aria-hidden", "true")
        place(puff, position, camera)
        const effect = flag === undefined ? undefined : takeEffect?.(count)
        if (effect) puff.append(effect)
        else particles(puff, flag === undefined ? STEEL : coloursOf(flag), burst)
        const last = puff.lastElementChild
        last?.addEventListener("animationend", (event) => {
            // Pieces of a custom effect can finish before the whole puff fades.
            if (event.target === last) remove(puff)
        })
        const timer = setTimeout(() => remove(puff), burst.lasts)
        container.append(puff)
        puffs.push({element: puff, position: position.clone(), timer})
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
        shown.textContent = number(count)
        const growth = streakGrowth(count)
        shown.style.transform = `scale(${growth})`
        if (!reducedMotion()) {
            shown.animate([{transform: `scale(${growth * 1.4})`}, {transform: `scale(${growth})`}], {
                duration: BUMP_MS,
                easing: "cubic-bezier(0.34, 1.56, 0.64, 1)",
            })
        }
    }

    const count = (position: THREE.Vector3, camera: THREE.Camera, burst: Burst, flag?: string) => {
        const count = streak.take()
        if (!reducedMotion()) puff(position, camera, burst, count, flag)
        if (shownStreak(count)) show(count, position, camera)
        clearTimeout(breaking)
        breaking = setTimeout(fade, STREAK_BREAK_MS)
        return count
    }

    return {
        take(position, camera, flag) {
            return count(position, camera, PUFF, flag)
        },

        hit(position, camera, last) {
            return count(position, camera, last ? SHATTER : SPARKS)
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
