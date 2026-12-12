import {useLayoutEffect, useRef, useState} from "react"
import {CheckoutInProgressError, PayFailure, Shop, ShopRefusal, ShopRefusedError} from "../../backends/shop.ts"
import {CheckoutTarget, pickedOf, Plan, PlanPrice, salePriceOf} from "../../domain/shop.ts"
import {sameTarget} from "../../domain/shopReturn.ts"
import {t} from "../../i18n/page.ts"
import {Key} from "../../i18n/translator.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {visitSource} from "../flags/mailVisit.ts"
import {rich} from "../../i18n/rich.tsx"
import "../support/Support.css"
import Money from "./Money.tsx"
import {Consent, FinePrint, Start} from "./PayTerms.tsx"
import PlanCards from "./PlanCards.tsx"
import SaleClock from "./SaleClock.tsx"
import {ShopContext, trackShop} from "./journey.ts"
import {useShopDisplay} from "./useShopDisplay.ts"
import {rememberDeparture} from "./shopReturn.ts"
import {useShop} from "./shopStore.ts"
import "./Shop.css"

export type PlanOfferProps = {
    shop: Shop
    // None: no plan and no pay button.
    plans: readonly PlanPrice[]
    target: CheckoutTarget
    starts: Start
    // Stripe's page.
    toCheckout: (url: string) => void
    // Back to what was there before the plans.
    onBack?: () => void
    // The shop refused the checkout: what is shown may be out of date.
    onRefused?: (refusal: ShopRefusal) => void
}

const FAILURES: Record<PayFailure, Key> = {
    "not-yours": "shop.refusal.notYours",
    "not-found": "shop.refusal.notFound",
    "unavailable": "shop.refusal.unavailable",
    "invalid": "shop.refusal.invalid",
    "failed": "shop.refusal.failed",
}

// The plans, the buyer's consent that the time starts once the flag is approved or at once, and Pay, to Stripe's page,
// with the source of the visit a mail's link started.
export default function PlanOffer(props: PlanOfferProps) {
    const {target, starts} = props
    const generation = useShop((store) => store.generation)
    const awaiting = useShop(({awaiting}) => awaiting && sameTarget(awaiting.target, target) ? awaiting : undefined)
    const key = target.kind === "submission" ? `submission:${target.id}` : `flag:${target.flag}`
    // A changed target, account or previous checkout always gets fresh, unchecked consent.
    return <>
        {awaiting && <div className="shop-offer">
            <p className="flag-status-line" role="status">{t(`news.shop.${awaiting.state}`)}</p>
            {awaiting.check && <button type="button" className="button button-secondary" onClick={awaiting.check}>
                {t("shop.checkPayment")}
            </button>}
        </div>}
        {(!awaiting || awaiting.resume) && <Offer key={`${key}:${starts}:${generation}:${awaiting?.resume?.id ?? ""}`}
                                                {...props} resume={awaiting?.resume}/>}
    </>
}

function Offer({shop, plans, target, starts, toCheckout, onBack, onRefused, resume}:
    PlanOfferProps & {resume?: {id: string, plan: Plan}}) {
    const chosen = useShop((store) => store.chosen)
    const choose = useShop((store) => store.choose)
    const sale = useShop((store) => store.sale)
    const applying = useShop(({applyingCredit}) => !!applyingCredit && sameTarget(applyingCredit, target))
    const [agreed, setAgreed] = useState(false)
    const [paying, setPaying] = useState(false)
    const [failure, setFailure] = useState<PayFailure>()
    const picked = pickedOf(plans, chosen)
    const sending = useRef<CheckoutTarget>()
    const entry = useFlagForm((form) => form.entry)
    const context: ShopContext = {entry, product: picked && `flag.${picked.plan}`, promo: !!sale}
    const detail = useShopDisplay<HTMLDivElement>("detail", context, !!picked)

    // If a player chose their credit, a cash checkout needs fresh consent even if they return to this offer.
    useLayoutEffect(() => {
        if (applying) setAgreed(false)
    }, [applying])

    useLayoutEffect(() => () => {
        if (sending.current && useShop.getState().opening === sending.current) useShop.setState({opening: undefined})
        sending.current = undefined
    }, [shop])

    if (picked === undefined) return null

    const pay = async () => {
        const {generation, applyingCredit} = useShop.getState()
        if (!agreed || sending.current || applyingCredit && sameTarget(applyingCredit, target)) return
        const current = () => sending.current === target && useShop.getState().generation === generation
        sending.current = target
        trackShop("intent", context)
        useShop.setState({opening: target})
        setPaying(true)
        setFailure(undefined)
        try {
            const source = visitSource()
            const page = await shop.checkout({
                plan: picked.plan, target, startsNow: true, ...(source ? {source} : {}),
                ...(resume ? {previousCheckoutId: resume.id} : {}),
            })
            if (!current()) return
            // Browser Back can bypass both of Stripe's return addresses.
            if (page.checkoutId) rememberDeparture(page.checkoutId)
            trackShop("checkout", context)
            toCheckout(page.url)
        } catch (e) {
            if (!current()) return
            sending.current = undefined
            useShop.setState({opening: undefined})
            setPaying(false)
            const {review} = useShop.getState()
            if (e instanceof CheckoutInProgressError && review) {
                setAgreed(false)
                review(e.checkoutId, target)
                return
            }
            if (!(e instanceof ShopRefusedError)) console.error("could not open the payment page", e)
            setFailure(e instanceof ShopRefusedError ? e.refusal : "failed")
            if (e instanceof ShopRefusedError) onRefused?.(e.refusal)
        }
    }

    return <div ref={detail} className="shop-offer" aria-busy={paying}>
        {sale && <SaleClock sale={sale}/>}
        <PlanCards plans={plans}
                   sale={sale}
                   picked={picked.plan}
                   disabled={paying}
                   onPick={(plan) => {
                       choose(plan)
                       if (resume) setAgreed(false)
                       setFailure(undefined)
                   }}/>
        <Consent starts={starts} agreed={agreed} disabled={paying || applying} onAgree={setAgreed}/>
        <div className="shop-actions">
            {onBack && <button type="button" className="button button-secondary" disabled={paying} onClick={onBack}>
                {t("common.back")}
            </button>}
            <button type="button"
                    className="button button-action shop-pay"
                    disabled={!agreed || paying || applying}
                    onClick={() => void pay()}>
                {paying ? t("common.loading")
                    : resume ? t(resume.plan === picked.plan ? "shop.resumeCheckout" : "shop.replaceCheckout")
                        : rich("shop.payPrice", {price: <Money price={sale ? salePriceOf(picked, sale) : picked}/>})}
            </button>
        </div>
        {failure && <p className="support-notice" role="alert">{t(FAILURES[failure])}</p>}
        <FinePrint renews={picked.renews}/>
    </div>
}
