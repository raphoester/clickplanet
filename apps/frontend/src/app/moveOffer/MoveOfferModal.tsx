import CountryFlag from "../components/CountryFlag.tsx"
import Modal from "../components/Modal.tsx"
import {t, translator} from "../../i18n/page.ts"
import {useMoveOffer} from "./moveOfferStore.ts"
import "./MoveOfferModal.css"

// No ×, no Escape, no backdrop: the account plays nothing until it answers.
export default function MoveOfferModal() {
    const offer = useMoveOffer((store) => store.offer)
    const confirming = useMoveOffer((store) => store.confirming)
    const sending = useMoveOffer((store) => store.sending)
    const failed = useMoveOffer((store) => store.failed)
    const pick = useMoveOffer((store) => store.pick)
    const back = useMoveOffer((store) => store.back)
    const confirm = useMoveOffer((store) => store.confirm)
    if (!offer) return null

    const flag = translator().country(offer.countryId)
    const title = <span className="move-offer-flag"><CountryFlag code={offer.countryId}/><span>{flag}</span></span>
    const footer = confirming === undefined
        ? <div className="move-offer-actions">
            <button type="button" className="button button-action" onClick={() => pick("move")}>
                {t("moveOffer.move")}
            </button>
            <button type="button" className="button button-secondary" onClick={() => pick("keep")}>
                {t("moveOffer.keep")}
            </button>
        </div>
        : <div className="move-offer-actions">
            <button type="button" className="button button-action" disabled={sending} onClick={() => void confirm()}>
                {t(confirming === "move" ? "moveOffer.move" : "moveOffer.keep")}
            </button>
            <button type="button" className="button button-secondary" disabled={sending} onClick={back}>
                {t("common.back")}
            </button>
        </div>

    return <Modal title={title} footer={footer} className="move-offer">
        <div aria-busy={sending || undefined}>
            <p className="move-offer-line">{t("moveOffer.question", {tiles: offer.tiles, flag})}</p>
            {confirming !== undefined && <p className="move-offer-sure">{t("moveOffer.sure")}</p>}
            {failed && <p className="move-offer-failed" role="alert">{t("moveOffer.failed")}</p>}
        </div>
    </Modal>
}
