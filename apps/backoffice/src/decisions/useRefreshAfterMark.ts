import {useEffect, useRef} from "react"

// The mark commits before the game's outbox subscribers can reverse the action.
// Recheck the open case after the relays have had time to run. Never repeat the write.
export function useRefreshAfterMark(subject: string, refresh: () => void) {
    const timer = useRef<number>()
    useEffect(() => () => window.clearTimeout(timer.current), [subject])
    return () => {
        refresh()
        window.clearTimeout(timer.current)
        timer.current = window.setTimeout(refresh, 3000)
    }
}
