import CountryFlag from "../components/CountryFlag.tsx"
import Modal from "../components/Modal.tsx"
import {t, translator} from "../../i18n/page.ts"
import {useMoveOffer} from "./moveOfferStore.ts"
import "./MoveOfferModal.css"

export default function MoveOfferModal() {
    const {offer, confirming, sending, failed, review, dismiss, confirm} = useMoveOffer()
    if (!offer) return null

    const flag = translator().country(offer.countryId)
    const title = <span className="move-offer-flag"><CountryFlag code={offer.countryId}/><span>{flag}</span></span>
    const footer = <div className="move-offer-actions">
        <button type="button" className="button button-action" disabled={sending}
                onClick={confirming ? () => void confirm() : review}>
            {t("moveOffer.move")}
        </button>
        <button type="button" className="button button-secondary" disabled={sending} onClick={dismiss}>
            {t(offer.acquired ? "moveOffer.keep" : "common.back")}
        </button>
    </div>

    return <Modal title={title} footer={footer} className="move-offer" onClose={sending ? undefined : dismiss}>
        <div aria-busy={sending || undefined}>
            <p className="move-offer-line">{offer.tiles === undefined
                ? t("moveOffer.questionMixed", {flag})
                : t("moveOffer.question", {tiles: offer.tiles, flag})}</p>
            <p>{t("moveOffer.rules")}</p>
            {confirming && <p className="move-offer-sure">{t("moveOffer.sure")}</p>}
            {failed && <p className="move-offer-failed" role="alert">{t("moveOffer.failed")}</p>}
        </div>
    </Modal>
}
