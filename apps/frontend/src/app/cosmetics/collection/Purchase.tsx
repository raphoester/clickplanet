import {useLayoutEffect, useRef, useState} from "react"
import EuroPrice from "../../components/EuroPrice.tsx"
import {t} from "../../../i18n/page.ts"
import {rich} from "../../../i18n/rich.tsx"
import {FinePrint} from "../../shop/PayTerms.tsx"
import type {CollectionOffer, CollectionProps} from "./collectionTypes.ts"

type PurchaseProps = Pick<CollectionProps, "busy" | "onBuy" | "onIntent"> & {
    offer: CollectionOffer
    price: string
    resume?: boolean
}

// A refreshed catalog can switch from a test to a real purchase, including on a resumed order.
export function Purchase(props: PurchaseProps) {
    return <Review key={JSON.stringify(props.offer)} {...props}/>
}

function Review({offer, price, busy, onBuy, onIntent, resume}: PurchaseProps) {
    const {productId, liveMode, amount, currency} = offer
    const [review, setReview] = useState(false)
    const [agreed, setAgreed] = useState(false)
    const purchase = useRef<HTMLDivElement>(null)
    const consent = useRef<HTMLInputElement>(null)
    const money = <bdi className="collection-price"><EuroPrice text={price}/></bdi>
    useLayoutEffect(() => {
        if (!review) return
        consent.current?.focus({preventScroll: true})
        purchase.current?.scrollIntoView?.({block: "center"})
    }, [review])

    return <div className="collection-purchase" ref={purchase}>
        {review && <label className="shop-consent">
            <input type="checkbox" className="check" ref={consent} checked={agreed} disabled={busy}
                   onChange={event => setAgreed(event.target.checked)}/>
            <span>{t(liveMode ? "collection.liveConsent" : "collection.consent")}</span>
        </label>}
        <div className="collection-actions">
            <button type="button" disabled={busy}
                    className={review ? "button button-secondary" : "button button-euros"}
                    onClick={() => {
                        if (!review) onIntent?.(productId)
                        setReview(!review)
                        setAgreed(false)
                    }}>
                <span>{review ? t("common.back") : resume ? t("shop.resumeCheckout") : rich("collection.buy", {price: money})}</span>
            </button>
            {review && <button type="button" className="button button-euros" disabled={!agreed || busy}
                               onClick={() => {
                                   const reviewed = consent.current
                                   if (!reviewed?.checked) return
                                   setAgreed(false)
                                   onBuy({productId, liveMode, amount, currency, startsNow: true},
                                       () => consent.current === reviewed)
                               }}>
                <span>{busy ? t("common.loading") : rich("shop.payPrice", {price: money})}</span>
            </button>}
        </div>
        {review && <FinePrint renews={false} cosmetics/>}
    </div>
}
