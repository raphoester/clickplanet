import {useEffect} from "react"
import type {MoveStatus} from "../../backends/backend.ts"
import {t} from "../../i18n/page.ts"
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

    return status && <MoveLine status={status}/>
}

function MoveLine({status}: {status: MoveStatus}) {
    const now = useNow()
    const {state, tiles, changeableAt, closesAt, roundEndsAt} = status
    if (roundEndsAt !== undefined && roundEndsAt <= now) return null

    const waiting = changeableAt !== undefined && changeableAt > now
    const closed = closesAt !== undefined && closesAt <= now
    // Suppress a stale invitation at the boundary. Only a fresh server answer can make it available again.
    const available = state === "available" && !closed && !waiting && tiles > 0
    const title = available ? t("shop.move.bring", {tiles})
        : state === "used" ? t("moveOffer.used")
            : state === "empty" && !closed && !waiting ? t("moveOffer.empty")
                : t("moveOffer.paused")

    return <aside className={available ? "shop-move shop-move--available" : "shop-move"}>
        <svg className="shop-move-tiles" width="38" height="42" viewBox="0 0 38 42" aria-hidden="true">
            <g stroke="var(--ink)" strokeWidth="2" strokeLinejoin="round">
                <path d="M3 19 19 11 35 19V31L19 39 3 31Z" fill="var(--secondary)"/>
                <path d="M3 11 19 3 35 11V23L19 31 3 23Z" fill="currentColor"/>
                <path d="M3 11 19 20 35 11M19 20V31" fill="none"/>
            </g>
            <path d="M8 11 19 6 30 11 19 17Z" fill="var(--cream)" opacity=".42"/>
            <path d="M20 21 34 13V22L20 29Z" fill="var(--ink)" opacity=".25"/>
        </svg>
        <div>
            <strong>{title}</strong>
            <p>{t("shop.move.rule")}</p>
            {state !== "used" && <div className="shop-move-times">
                {waiting && <span>{t("shop.move.change", {time: describeEnd(changeableAt, now)})}</span>}
                {closesAt !== undefined && !closed && <span>{t("shop.move.close", {time: describeEnd(closesAt, now)})}</span>}
            </div>}
        </div>
    </aside>
}
