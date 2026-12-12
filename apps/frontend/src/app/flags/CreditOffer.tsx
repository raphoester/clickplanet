import {useState} from "react"
import {CreditRefusedError, FlagSubmitter} from "../../backends/flags.ts"
import {creditsByPeriod} from "../../domain/flagSubmissions.ts"
import {CheckoutTarget} from "../../domain/shop.ts"
import {sameTarget} from "../../domain/shopReturn.ts"
import {useShop} from "../shop/shopStore.ts"
import {t} from "../../i18n/page.ts"
import {useFlagSubmissions} from "./submissionsStore.ts"
import "./FlagSubmission.css"

type Using = "idle" | "sending" | "refused" | "failed"

const USING_LINES = {
    refused: "credit.refused",
    failed: "credit.failed",
} as const

// The flag time the account holds, one button per length: its time goes to the flag at once.
export default function CreditOffer({submitter, target}: {submitter: FlagSubmitter, target: CheckoutTarget}) {
    const credits = useFlagSubmissions((store) => store.credits)
    const pending = useShop(({awaiting, opening}) =>
        !!(awaiting && sameTarget(awaiting.target, target) || opening && sameTarget(opening, target)))
    const [using, setUsing] = useState<Using>("idle")
    const held = creditsByPeriod(credits)
    if (pending || held.length === 0) return null

    const use = (credit: string) => {
        setUsing("sending")
        submitter.useCredit(credit, target).then(
            () => setUsing("idle"),
            (e: unknown) => {
                if (!(e instanceof CreditRefusedError)) console.error("could not use the flag time held", e)
                setUsing(e instanceof CreditRefusedError ? "refused" : "failed")
            },
        ).finally(() => useFlagSubmissions.getState().refresh())
    }

    return <div className="flag-credits">
        {held.map(({period, first}) => <button key={period}
                                                type="button"
                                                className="button button-action support-wide"
                                                disabled={using === "sending"}
                                                onClick={() => use(first)}>
            {t("credit.use", {time: t(`shop.plan.${period}`)})}
        </button>)}
        {(using === "refused" || using === "failed") && <p className="support-notice" role="alert">{t(USING_LINES[using])}</p>}
    </div>
}
