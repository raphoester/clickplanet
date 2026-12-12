import {useLayoutEffect, useRef, useState} from "react"
import {createPortal} from "react-dom"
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
    // On compact screens the flag review keeps this one action row in its footer.
    actionsIn?: HTMLElement | null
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

function Offer({shop, plans, target, starts, toCheckout, onBack, onRefused, resume, actionsIn}:
    PlanOfferProps & {resume?: {id: string, plan: Plan}}) {
    const chosen = useShop((store) => store.chosen)
    const choose = useShop((store) => store.choose)
    const sale = useShop((store) => store.sale)
    const applying = useShop(({applyingCredit}) => !!applyingCredit && sameTarget(applyingCredit, target))
    const [agreed, setAgreed] = useState(false)
    const opening = useShop((state) => state.opening)
    const paying = !!opening && sameTarget(opening, target)
    const [failure, setFailure] = useState<PayFailure>()
    const picked = pickedOf(plans, chosen, resume?.plan)
    const sending = useRef<CheckoutTarget>()
    const entry = useFlagForm((form) => form.entry)
    const context: ShopContext = {entry, product: picked && `flag.${picked.plan}`, promo: !!sale}
    const detail = useShopDisplay<HTMLDivElement>("detail", context, !!picked)

    // If a player chose their credit, a cash checkout needs fresh consent even if they return to this offer.
    useLayoutEffect(() => {
        if (applying) setAgreed(false)
    }, [applying])

    useLayoutEffect(() => () => {
        // Dismissal cancels permission to redirect. The request still owns the buyer's choice until it answers.
        sending.current = undefined
    }, [shop])

    if (picked === undefined) return null

    const pay = async () => {
        const {opening, applyingCredit} = useShop.getState()
        if (!agreed || opening || applyingCredit && sameTarget(applyingCredit, target)) return
        const request = {...target}
        sending.current = request
        useShop.setState({opening: request})
        trackShop("intent", context)
        setFailure(undefined)
        try {
            const source = visitSource()
            const page = await shop.checkout({
                plan: picked.plan, target, startsNow: true, ...(source ? {source} : {}),
                ...(resume ? {previousCheckoutId: resume.id} : {}),
            })
            if (useShop.getState().opening !== request) return
            if (sending.current !== request) {
                // A payable page exists, but the buyer left. Never reopen the form or navigate on their behalf.
                leaveOffer(target, page.checkoutId, picked.plan)
                return
            }
            // Browser Back can bypass both of Stripe's return addresses.
            if (page.checkoutId) rememberDeparture(page.checkoutId)
            trackShop("checkout", context)
            toCheckout(page.url)
            // A cached page can come back even with sessionStorage disabled. Keep a manual check in memory.
            const {opening, review} = useShop.getState()
            if (opening !== request) return
            const id = page.checkoutId
            useShop.setState({opening: undefined, awaiting: id ? {
                target, state: "checking", check: review && (() => review(id, target)),
            } : undefined})
        } catch (e) {
            if (useShop.getState().opening !== request) return
            if (sending.current !== request) {
                leaveOffer(target, e instanceof CheckoutInProgressError ? e.checkoutId : undefined)
                return
            }
            sending.current = undefined
            useShop.setState({opening: undefined})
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

    const actions = <div className="shop-actions">
        {onBack && <button type="button" className="button button-secondary" disabled={paying} onClick={onBack}>
            {t("common.back")}
        </button>}
        <button type="button"
                className="button button-action shop-pay"
                disabled={!agreed || !!opening || applying}
                onClick={() => void pay()}>
            {paying ? t("common.loading")
                : resume ? t(resume.plan === picked.plan ? "shop.resumeCheckout" : "shop.replaceCheckout")
                    : rich("shop.payPrice", {price: <Money price={sale ? salePriceOf(picked, sale) : picked}/>})}
        </button>
    </div>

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
        {actionsIn ? createPortal(actions, actionsIn) : actions}
        {failure && <p className="support-notice" role="alert">{t(FAILURES[failure])}</p>}
        <FinePrint renews={picked.renews}/>
    </div>
}

// Keep the buyer's checkout available for an explicit check or resume. An ordinary failure releases the offer.
function leaveOffer(target: CheckoutTarget, id?: string, plan?: Plan) {
    const {review, awaiting} = useShop.getState()
    if (!id || awaiting && !sameTarget(awaiting.target, target)) {
        useShop.setState({opening: undefined})
        return
    }
    useShop.setState({opening: undefined, awaiting: {
        target, state: "pending", check: review && (() => review(id, target)),
        resume: plan && {id, plan},
    }})
}
