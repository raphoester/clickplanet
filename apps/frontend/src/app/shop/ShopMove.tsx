import {useEffect, useLayoutEffect, useRef} from "react"
import {InfoIcon} from "@clickplanet/ui/icons.tsx"
import Art from "../art/Art.tsx"
import type {MoveStatus} from "../../backends/backend.ts"
import {t, translator} from "../../i18n/page.ts"
import {describeEnd} from "../endTime.ts"
import {useMoveOffer} from "../moveOffer/moveOfferStore.ts"
import {useNow} from "../season/useNow.ts"
import "./ShopMove.css"

// The same read as the country picker. A preview never chooses a destination or spends an allowance.
export default function ShopMove() {
    const status = useMoveOffer((store) => store.status)
    const refresh = useMoveOffer((store) => store.refresh)
    useEffect(() => {
        void refresh().catch(() => {})
    }, [refresh])

    const now = useNow()
    if (!status || (status.roundEndsAt !== undefined && status.roundEndsAt <= now)) return null
    return <MoveLine status={status} now={now}/>
}

function MoveLine({status, now}: {status: MoveStatus, now: number}) {
    const {state, tiles, changeableAt, closesAt} = status
    const details = useRef<HTMLDetailsElement>(null)
    // The server can withdraw the offer while the player is reading the rules.
    useLayoutEffect(() => {
        const line = details.current
        return () => {
            if (line?.contains(document.activeElement)) {
                const dialog = line.closest<HTMLElement>('[role="dialog"]')
                const first = dialog?.querySelector<HTMLButtonElement>('button:enabled:not([tabindex="-1"])')
                first?.focus({preventScroll: true})
            }
        }
    }, [])

    const waiting = changeableAt !== undefined && changeableAt > now
    const closed = closesAt !== undefined && closesAt <= now
    // Suppress a stale invitation at the boundary. Only a fresh server answer can make it available again.
    const available = state === "available" && !closed && !waiting && tiles > 0
    const title = available ? t("shop.move.limit")
        : state === "used" ? t("moveOffer.used")
            : state === "empty" && !closed && !waiting ? t("moveOffer.empty")
                : t("moveOffer.paused")

    return <details ref={details} className="shop-move" onToggle={({currentTarget}) => {
        if (currentTarget.open) currentTarget.scrollIntoView?.({block: "nearest"})
    }}>
        {/* Include the native disclosure in the dialog's Tab loop even when it is the last control. */}
        <summary tabIndex={0}>
            <span className="shop-move-art" aria-hidden="true">
                <TileStack/>
                {available && <>
                    <bdi>{translator().number(tiles)}</bdi>
                    <svg className="shop-move-arrow" width="20" height="20" viewBox="0 0 20 20" fill="none"
                         stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
                        <path d="M2 10h15m-6-6 6 6-6 6"/>
                    </svg>
                    <Art name="flag" size={28}/>
                </>}
            </span>
            <span>
                {available && <span className="sr-only">{t("shop.move.bring", {tiles})}</span>}
                {title}
                {state !== "used" && waiting && <small>{t("shop.move.change", {time: describeEnd(changeableAt, now)})}</small>}
            </span>
            <InfoIcon/>
        </summary>
        <p>{t("shop.move.rule")} {t("shop.move.pauseRule")}</p>
    </details>
}

function TileStack() {
    return <svg width="28" height="32" viewBox="0 0 38 42">
        <g stroke="var(--ink)" strokeWidth="2" strokeLinejoin="round">
            <path d="M3 19 19 11 35 19V31L19 39 3 31Z" fill="var(--euros)"/>
            <path d="M3 11 19 3 35 11V23L19 31 3 23Z" fill="currentColor"/>
            <path d="M3 11 19 20 35 11M19 20V31" fill="none"/>
        </g>
        <path d="M8 11 19 6 30 11 19 17Z" fill="var(--cream)" opacity=".42"/>
        <path d="M20 21 34 13V22L20 29Z" fill="var(--ink)" opacity=".25"/>
    </svg>
}
