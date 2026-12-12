import {useState} from "react"
import {CheckoutInProgressError} from "../../backends/shop.ts"
import {CreditRefusedError, FlagSubmitter} from "../../backends/flags.ts"
import {creditsByPeriod} from "../../domain/flagSubmissions.ts"
import {CheckoutTarget} from "../../domain/shop.ts"
import {sameTarget} from "../../domain/shopReturn.ts"
import {useShop} from "../shop/shopStore.ts"
import {t} from "../../i18n/page.ts"
import {useFlagSubmissions} from "./submissionsStore.ts"
import "./FlagSubmission.css"

type Using = "idle" | "refused" | "failed"

const USING_LINES = {
    refused: "credit.refused",
    failed: "credit.failed",
} as const

// The flag time the account holds, one button per length: its time goes to the flag at once.
export default function CreditOffer({submitter, target}: {submitter: FlagSubmitter, target: CheckoutTarget}) {
    const credits = useFlagSubmissions((store) => store.credits)
    const pending = useShop(({awaiting, opening}) =>
        !!(awaiting && sameTarget(awaiting.target, target) || opening && sameTarget(opening, target)))
    const applying = useShop((state) => !!state.applyingCredit)
    const [using, setUsing] = useState<Using>("idle")
    const held = creditsByPeriod(credits)
    if (pending || held.length === 0) return null

    const apply = async (credit: string) => {
        const {opening, awaiting, applyingCredit} = useShop.getState()
        if (applyingCredit || opening && sameTarget(opening, target) || awaiting && sameTarget(awaiting.target, target)) return
        const request = {...target}
        useShop.setState({applyingCredit: request})
        setUsing("idle")
        try {
            await submitter.useCredit(credit, target)
        } catch (e) {
            if (useShop.getState().applyingCredit !== request) return
            const {review} = useShop.getState()
            if (e instanceof CheckoutInProgressError && review) {
                review(e.checkoutId, target)
                return
            }
            if (!(e instanceof CreditRefusedError)) console.error("could not use the flag time held", e)
            setUsing(e instanceof CreditRefusedError ? "refused" : "failed")
        } finally {
            if (useShop.getState().applyingCredit === request) {
                useShop.setState({applyingCredit: undefined})
                useFlagSubmissions.getState().refresh()
            }
        }
    }

    return <div className="flag-credits">
        {held.map(({period, first}) => <button key={period}
                                                type="button"
                                                className="button button-action support-wide"
                                                disabled={applying}
                                                onClick={() => void apply(first)}>
            {t("credit.use", {time: t(`shop.plan.${period}`)})}
        </button>)}
        {(using === "refused" || using === "failed") && <p className="support-notice" role="alert">{t(USING_LINES[using])}</p>}
    </div>
}
