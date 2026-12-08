import {useEffect, useState} from "react"

// Under it the room is a phone's: the CSS breaks at the same width.
export const WIDE = "(min-width: 760px)"

export function wideNow(): boolean {
    return window.matchMedia?.(WIDE).matches ?? false
}

export function useWide(): boolean {
    const [wide, setWide] = useState(wideNow)

    useEffect(() => {
        const query = window.matchMedia?.(WIDE)
        if (query === undefined) return
        const onChange = () => setWide(query.matches)
        query.addEventListener("change", onChange)
        return () => query.removeEventListener("change", onChange)
    }, [])

    return wide
}
