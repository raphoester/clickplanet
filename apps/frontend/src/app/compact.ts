import {useEffect, useState} from "react"

export const COMPACT = "(max-width: 768px), (max-height: 600px)"

// A phone held sideways, or a small 16:9 frame: the phone form, its tabs a rail on the left; see docs/screen.md.
// Every stylesheet's rules for it use this query, and it holds only inside COMPACT; wider than NARROW_PHONE, as an
// upright phone with its keyboard open can be wider than high.
export const LANDSCAPE = "(min-width: 481px) and (max-height: 600px) and (orientation: landscape)"

// The desktop frame where the board and the chat start folded until the player opens one; see docs/screen.md.
export const SMALL_FRAME = "(max-width: 1599px)"

// The dock's narrow width in index.css.
export const NARROW_DOCK = "(max-width: 1279px)"

// A phone held upright, whose dock has room for two bonuses beside All; see docs/charges.md.
export const NARROW_PHONE = "(max-width: 480px)"

export const STAGE_TALL = "(min-height: 820px)"

const matches = (query: string) => window.matchMedia?.(query).matches ?? false

function useMatches(query: string): boolean {
    const [matched, setMatched] = useState(() => matches(query))

    useEffect(() => {
        const list = window.matchMedia?.(query)
        if (!list?.addEventListener) return

        const change = () => setMatched(list.matches)
        list.addEventListener("change", change)
        return () => list.removeEventListener("change", change)
    }, [query])

    return matched
}

export const useCompact = () => useMatches(COMPACT)

export const useLandscape = () => useMatches(LANDSCAPE)

export const useSmallFrame = () => useMatches(SMALL_FRAME)

export const useNarrowDock = () => useMatches(NARROW_DOCK)

export const useNarrowPhone = () => useMatches(NARROW_PHONE)

export const useStageTall = () => useMatches(STAGE_TALL)
