import {useEffect, useRef} from "react"
import {usePageVisible} from "@clickplanet/ui/usePageVisible.ts"
import {ShopContext, trackShop} from "./journey.ts"

type Display = "exposure" | "visit" | "impression" | "detail" | "preview" | "auth_required"

// A mounted button or a price below the fold may never be visible. Count one sighting per display,
// including a tab which becomes visible later. Without an observer, leave exposure unknown.
export function useShopDisplay<T extends HTMLElement>(event: Display, context: ShopContext, active = true) {
    const {entry, product, promo} = context
    const ref = useRef<T>(null)
    const seen = useRef(false)
    const visible = usePageVisible()
    useEffect(() => {
        if (!active) seen.current = false
        const element = ref.current
        if (!visible || !active || !element || seen.current || typeof IntersectionObserver === "undefined") return
        let live = true
        const observer = new IntersectionObserver(([sighting]) => {
            if (!live || seen.current || document.hidden || !sighting?.isIntersecting || sighting.intersectionRatio < 0.1) return
            seen.current = true
            observer.disconnect()
            trackShop(event, {entry, product, promo})
        }, {threshold: 0.1})
        observer.observe(element)
        return () => {
            live = false
            observer.disconnect()
        }
    }, [active, visible, event, product, entry, promo])
    return ref
}
