import {useState} from "react"
import {useCompact} from "../compact.ts"

// Keep the price and the same Pay button in view on a phone. Plans, consent and terms still scroll together.
export function useReviewActions(offered: boolean) {
    const compact = useCompact()
    const [slot, setSlot] = useState<HTMLDivElement | null>(null)
    const pinned = offered && compact
    return {
        footer: pinned ? <div ref={setSlot} className="flag-review-actions"/> : undefined,
        slot: pinned ? slot : null,
    }
}
