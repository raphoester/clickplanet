import {useEffect, useRef} from "react"

export const AWARD_MS = 2900

export const DISMISS_GRACE_MS = 400

// A passing card goes by itself after AWARD_MS, or at a tap once it had time to be seen.
export function usePassingAward(onDone: () => void, shown: unknown) {
    const done = useRef(onDone)
    useEffect(() => {
        done.current = onDone
    }, [onDone])

    useEffect(() => {
        function dismiss() {
            cleanup()
            done.current()
        }
        const timer = setTimeout(dismiss, AWARD_MS)
        const grace = setTimeout(() => window.addEventListener("pointerdown", dismiss, true), DISMISS_GRACE_MS)
        function cleanup() {
            clearTimeout(grace)
            clearTimeout(timer)
            window.removeEventListener("pointerdown", dismiss, true)
        }
        return cleanup
    }, [shown])
}
