import {useState} from "react"
import {AppealRefusal, AppealRefusedError, FlagSubmitter} from "../../backends/flags.ts"
import {Shop, ShopRefusal} from "../../backends/shop.ts"
import {appealable, changeable, creditable, renamable, shownOf, Submission} from "../../domain/flagSubmissions.ts"
import {payable} from "../../domain/shop.ts"
import {t} from "../../i18n/page.ts"
import Modal from "../components/Modal.tsx"
import PlanOffer from "../shop/PlanOffer.tsx"
import ShopMove from "../shop/ShopMove.tsx"
import {useFlagOffers, useFlagPayments} from "../shop/flagOffers.ts"
import {capitalOf, coordinatesOf} from "./coordinates.ts"
import CreditOffer from "./CreditOffer.tsx"
import FlagCard from "./FlagCard.tsx"
import {Draft, useFlagForm} from "./flagFormStore.ts"
import FlagNote from "./FlagNote.tsx"
import {useFlags} from "./flagsStore.ts"
import {SubmissionStateChip} from "./SubmissionStateChip.tsx"
import SubmissionLine from "./SubmissionLine.tsx"
import {useFlagSubmissions, useVerdictReads} from "./submissionsStore.ts"
import {FlagShooter, useMapShot} from "./mapShot.ts"
import {usePreview} from "./usePreview.ts"
import {useReviewActions} from "./useReviewActions.tsx"
import "./FlagSubmission.css"

export type FlagPaywallProps = {
    // As sent or found: a newer read of it wins.
    submission: Submission
    typed?: Draft
    // The map at the capital with the flag on it.
    shooter: FlagShooter
    // Asks a person to look again at the judge's rejection.
    submitter: FlagSubmitter
    shop: Shop
    // Stripe's page.
    toCheckout: (url: string) => void
}

// A checkout refused for a flag sent: another flag may have taken its name since it was read, which a read tells.
function readAgain(refusal: ShopRefusal) {
    if (refusal === "unavailable") useFlagSubmissions.getState().refresh()
}

// Step 2: the flag made, its review's verdict as it comes, and the plans once. Pay never waits for the verdict; a
// rejection shows before any payment.
export default function FlagPaywall({submission: sent, typed, shooter, submitter, shop, toCheckout}: FlagPaywallProps) {
    const read = useFlagSubmissions((store) => store.submissions.find(({id}) => id === sent.id))
    const back = useFlagForm((form) => form.back)
    const close = useFlagForm((form) => form.close)
    const catalog = useFlags((store) => store.catalog)
    const {plans, selling} = useFlagOffers()
    const submission = read ?? sent
    const preview = usePreview(typed?.file)
    const shot = useMapShot(shooter, typed?.pinned?.pin ?? submission.pin, typed?.file ?? submission.picture)
    useVerdictReads(submission.state === "waiting")

    const shown = shownOf(submission, catalog)
    const canPay = payable(submission)
    const target = {kind: "submission", id: submission.id} as const
    const paymentFor = useFlagPayments()
    const {notice, checking} = paymentFor(target)
    const offered = selling && canPay && !notice
    const actions = useReviewActions(offered)
    const toChange = changeable(submission) && !checking ? () => back(submission) : undefined
    const capital = typed?.pinned ? capitalOf(typed.pinned) : submission.pin && coordinatesOf(submission.pin)

    // Another flag took its name: it is sent again under another, and nothing is sold for it.
    const footer = submission.state === "rejected" || renamable(submission)
        ? <button type="button" className="button button-action support-wide" onClick={() => back(submission)}>
            {submission.state === "rejected" ? t("flagSubmission.fix") : t("flagSubmission.rename")}
        </button>
        : toChange && !offered
            ? <button type="button" className="button button-secondary support-wide" onClick={toChange}>{t("common.back")}</button>
            : undefined

    return <Modal title={t("flagSubmission.yours")} footer={actions.footer ?? footer} onClose={close} className={offered ? "shop-modal" : undefined}>
        <div className="flag-status">
            <FlagCard name={submission.name}
                      shot={shot}
                      picture={submission.picture?.url ?? preview}
                      capital={capital}
                      chip={<SubmissionStateChip state={shown.state}/>}/>
            {!(canPay && notice) &&
                <p className="flag-status-line" role="status"><SubmissionLine shown={shown} selling={selling}/></p>}
            {submission.state === "rejected" && submission.rejection?.note && <FlagNote text={submission.rejection.note}/>}
            {appealable(submission) && <AskAPerson submission={submission} submitter={submitter}/>}
            {offered && <ShopMove/>}
            {creditable(submission) && <CreditOffer submitter={submitter} target={target}/>}
            {canPay && <PlanOffer key={submission.id}
                                  actionsIn={actions.slot}
                                  shop={shop}
                                  plans={plans}
                                  flagName={submission.name}
                                  waiting={submission.state === "waiting"}
                                  target={target}
                                  starts="approved"
                                  toCheckout={toCheckout}
                                  onBack={toChange}
                                  onRefused={readAgain}/>}
        </div>
    </Modal>
}

type Asking = "idle" | "sending" | AppealRefusal | "failed"

const ASKING_LINES = {
    refused: "flagSubmission.appealRefused",
    failed: "flagSubmission.appealFailed",
} as const

// The judge's rejection looked at again by a person, once: the flag waits for the team.
function AskAPerson({submission, submitter}: {submission: Submission, submitter: FlagSubmitter}) {
    const changed = useFlagSubmissions((store) => store.changed)
    const [asking, setAsking] = useState<Asking>("idle")
    const ask = () => {
        setAsking("sending")
        submitter.appealSubmission(submission.id).then(
            (appealed) => {
                changed(appealed)
                setAsking("idle")
            },
            (e: unknown) => {
                if (!(e instanceof AppealRefusedError)) console.error("could not ask a person to look again", e)
                setAsking(e instanceof AppealRefusedError ? e.refusal : "failed")
            },
        )
    }
    return <>
        <button type="button" className="button button-secondary flag-status-appeal" disabled={asking === "sending"} onClick={ask}>
            {asking === "sending" ? t("flagSubmission.sending") : t("flagSubmission.appeal")}
        </button>
        {asking !== "idle" && asking !== "sending" && <p className="support-notice" role="alert">{t(ASKING_LINES[asking])}</p>}
    </>
}
