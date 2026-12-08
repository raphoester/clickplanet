import {useEffect} from "react";
import {PlaySound} from "./soundPlayer.ts";

export const PANEL_OPENED = "clickplanet:panel-opened"

const BUTTONS = ".button, .icon-button, .menu-tile, .menu-rail-item, .tab-bar-tab"

const FINE_HOVER = "(hover: hover) and (pointer: fine)"

const canHoverFinely = () => typeof window.matchMedia === "function" && window.matchMedia(FINE_HOVER).matches

// A panel plays it as it opens: when it mounts, or when `open` turns true.
export function usePanelSound(open = true) {
    useEffect(() => {
        if (open) window.dispatchEvent(new Event(PANEL_OPENED))
    }, [open])
}

function buttonOf(target: EventTarget | null): Element | undefined {
    if (!(target instanceof Element)) return undefined
    const button = target.closest(BUTTONS)
    if (!button || button.matches(":disabled") || button.getAttribute("aria-disabled") === "true") return undefined
    return button
}

// One listener on the window for every button, so no component plays them itself. The globe's canvas is no button.
export function listenForInterfaceSounds(play: PlaySound, canHover: () => boolean = canHoverFinely): () => void {
    const options = {capture: true}

    const onDown = (event: PointerEvent) => {
        if (event.button !== 0) return
        if (buttonOf(event.target)) play("press")
    }

    // A pointer moving inside a button crosses its children: only the way in ticks.
    const onOver = (event: PointerEvent) => {
        if (event.pointerType !== "mouse" || !canHover()) return
        const button = buttonOf(event.target)
        if (!button) return
        if (event.relatedTarget instanceof Node && button.contains(event.relatedTarget)) return
        play("hover")
    }

    const onPanel = () => play("panel")

    window.addEventListener("pointerdown", onDown, options)
    window.addEventListener("pointerover", onOver, options)
    window.addEventListener(PANEL_OPENED, onPanel)
    return () => {
        window.removeEventListener("pointerdown", onDown, options)
        window.removeEventListener("pointerover", onOver, options)
        window.removeEventListener(PANEL_OPENED, onPanel)
    }
}
