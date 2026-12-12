import {useLayoutEffect, useRef, useState} from "react"
import {t} from "../../../i18n/page.ts"
import {rich} from "../../../i18n/rich.tsx"
import {FinePrint} from "../../shop/PayTerms.tsx"
import type {CollectionProps} from "./collectionTypes.ts"

type PurchaseProps = Pick<CollectionProps, "busy" | "onBuy" | "onIntent"> & {
    productId: string
    price: string
    resume?: boolean
}

// This subtree belongs to one offer. Changing the product, its contents or its price discards the consent.
export function Purchase({productId, price, busy, onBuy, onIntent, resume}: PurchaseProps) {
    const [review, setReview] = useState(false)
    const [agreed, setAgreed] = useState(false)
    const open = useRef<HTMLButtonElement>(null)
    const consent = useRef<HTMLInputElement>(null)
    const money = <bdi className="shop-currency">{price}</bdi>
    useLayoutEffect(() => {
        if (review) consent.current?.focus()
    }, [review])

    return <div className="collection-purchase">
        {review && <label className="shop-consent">
            <input type="checkbox" ref={consent} checked={agreed} disabled={busy}
                   onChange={event => setAgreed(event.target.checked)}/>
            <span>{t("collection.consent")}</span>
        </label>}
        <div className="collection-actions">
            <button type="button" ref={open} disabled={busy}
                    className={review ? "button button-secondary" : "button button-action"}
                    onClick={() => {
                        if (!review) onIntent?.(productId)
                        setReview(!review)
                        setAgreed(false)
                    }}>
                {review ? t("common.back") : resume ? t("shop.resumeCheckout") : rich("collection.buy", {price: money})}
            </button>
            {review && <button type="button" className="button button-action" disabled={!agreed || busy}
                               onClick={() => {
                                   setAgreed(false)
                                   onBuy({productId, startsNow: true})
                               }}>
                {busy ? t("common.loading") : rich("shop.payPrice", {price: money})}
            </button>}
        </div>
        {review && <FinePrint renews={false} cosmetics/>}
    </div>
}
