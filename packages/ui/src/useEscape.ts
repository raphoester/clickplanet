import {useEffect, useRef} from "react";

const escapes: {current: () => void}[] = []

function onEscapeKey(event: KeyboardEvent) {
    if (event.key !== "Escape") return
    if (document.querySelector('[role="dialog"][aria-modal="true"]')) return
    const innermost = escapes.at(-1)
    if (!innermost) return
    event.preventDefault()
    innermost.current()
}

// Escape closes the innermost thing that asked, and nothing under an open modal.
export function useEscape(onClose: () => void) {
    const latest = useRef(onClose)
    latest.current = onClose

    useEffect(() => {
        escapes.push(latest)
        if (escapes.length === 1) document.addEventListener("keydown", onEscapeKey)
        return () => {
            escapes.splice(escapes.indexOf(latest), 1)
            if (escapes.length === 0) document.removeEventListener("keydown", onEscapeKey)
        }
    }, [latest])
}
