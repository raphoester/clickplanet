import {useState} from "react"
import {CheckoutInProgressError} from "../../backends/shop.ts"
import {CreditRefusedError, FlagSubmitter} from "../../backends/flags.ts"
import {creditsByPeriod} from "../../domain/flagSubmissions.ts"
import {CheckoutTarget} from "../../domain/shop.ts"
import {sameTarget} from "../../domain/shopReturn.ts"
import {useFlagPayments} from "../shop/flagOffers.ts"
import {useWallet} from "../wallet/walletStore.ts"
import {CreditUse, useShop} from "../shop/shopStore.ts"
import {t} from "../../i18n/page.ts"
import {useFlagForm} from "./flagFormStore.ts"
import {useFlags} from "./flagsStore.ts"
import {useFlagSubmissions} from "./submissionsStore.ts"
import "./FlagSubmission.css"

// The server can finish a disconnected spend for seven seconds. Seeing the credit still held during that
// window cannot release the choice. Only a new read after the window can do that.
const CREDIT_SETTLE_MS = 10_000

function reconcile(request: CreditUse, endsAt: number | undefined) {
    const until = Date.now() + CREDIT_SETTLE_MS
    const check = async (owner: CreditUse) => {
        if (useShop.getState().applyingCredit !== owner) return
        const checking = {...request, checking: true}
        useShop.setState({applyingCredit: checking})
        const early = Date.now() < until
        const [mine, catalog] = await Promise.all([useFlagSubmissions.getState().refresh(), useFlags.getState().refresh()])
        if (useShop.getState().applyingCredit !== checking) return

        const held = mine?.credits.some(({id}) => id === request.creditId)
        const sold = request.kind === "flag" ? catalog?.soldOf(request.flag) : undefined
        const delivered = request.kind === "flag"
            ? sold && endsAt !== undefined && sold.endsAt > endsAt && mine?.held.some(({code}) => code === request.flag)
            : mine?.submissions.some(({id, state}) => id === request.id && state === "opened")
        if (held === false && delivered) {
            // Show the updated expiry and balance. Another extension needs a deliberate visit to this flag.
            const {step, toHub} = useFlagForm.getState()
            if (request.kind === "flag" && step.kind === "flag" && step.flag === request.flag) toHub()
            useShop.setState({applyingCredit: undefined})
            return
        }
        if (held && !early && (request.kind === "submission" || sold)) {
            useShop.setState({applyingCredit: undefined})
            return
        }
        // A missing credit alone does not establish where its time went. Keep the guard across dismissal.
        const pending = {...request, check: () => void check(pending)}
        useShop.setState({applyingCredit: pending})
        if (early && mine) setTimeout(pending.check, Math.max(0, until - Date.now()))
    }
    void check(request)
}

// The flag time the account holds, one button per length: its time goes to the flag at once.
export default function CreditOffer({submitter, target}: {submitter: FlagSubmitter, target: CheckoutTarget}) {
    const credits = useFlagSubmissions((store) => store.credits)
    const paymentFor = useFlagPayments()
    const {pending, awaiting} = paymentFor(target)
    const starting = useShop(({opening}) => !!opening && sameTarget(opening, target))
    const applying = useShop((state) => state.applyingCredit)
    const [refused, setRefused] = useState(false)
    const held = creditsByPeriod(credits)
    if (pending || awaiting || starting) return null
    if (applying?.checking || applying?.check) return <div className="flag-credits">
        <p className="flag-status-line" role="status">{t(applying.checking ? "news.shop.checking" : "news.shop.unconfirmed")}</p>
        {applying.check && <button type="button" className="button button-secondary" onClick={applying.check}>
            {t("collection.checkStatus")}
        </button>}
    </div>
    if (held.length === 0) return null

    const apply = async (creditId: string) => {
        const {opening, awaiting, applyingCredit} = useShop.getState()
        const {pendingTarget} = useWallet.getState()
        if (pendingTarget && sameTarget(pendingTarget, target)) return
        if (applyingCredit || opening && sameTarget(opening, target) || awaiting && sameTarget(awaiting.target, target)) return
        if (!useFlagSubmissions.getState().credits.some(({id}) => id === creditId)) return
        const request = {...target, creditId}
        const endsAt = target.kind === "flag" ? useFlags.getState().catalog.soldOf(target.flag)?.endsAt : undefined
        useShop.setState({applyingCredit: request})
        setRefused(false)
        try {
            await submitter.useCredit(creditId, target)
        } catch (e) {
            if (useShop.getState().applyingCredit !== request) return
            const {review} = useShop.getState()
            if (e instanceof CheckoutInProgressError && review) {
                review(e.checkoutId, target)
            } else if (e instanceof CreditRefusedError) {
                setRefused(true)
            } else {
                console.error("could not confirm the use of flag time", e)
                reconcile(request, endsAt)
                return
            }
        }
        if (useShop.getState().applyingCredit !== request) return
        useShop.setState({applyingCredit: undefined})
        void useFlagSubmissions.getState().refresh()
        void useFlags.getState().refresh()
    }

    return <div className="flag-credits">
        {held.map(({period, first}) => <button key={period}
                                                type="button"
                                                className="button button-action support-wide"
                                                disabled={!!applying}
                                                onClick={() => void apply(first)}>
            {t("credit.use", {time: t(`shop.plan.${period}`)})}
        </button>)}
        {refused && <p className="support-notice" role="alert">{t("credit.refused")}</p>}
    </div>
}
