import Modal from "./Modal.tsx";
import RefusalHead from "./RefusalHead.tsx";
import {BotIcon} from "@clickplanet/ui/icons.tsx";
import {useRefusedClicks} from "../clicks/refusedClicksStore.ts";
import {t} from "../../i18n/page.ts";
import {rich} from "../../i18n/rich.tsx";
import "./SessionUnavailableModal.css"

export default function SessionUnavailableModal() {
    const reason = useRefusedClicks((refused) => refused.sessionFailure)
    const dismiss = useRefusedClicks((refused) => refused.dismissSessionUnavailable)
    if (!reason) return null

    return <Modal
        title={t(reason === "verification" ? "dialog.browserCheckTitle" : "dialog.browserCheckHead")}
        footer={<button type="button" className="button button-action" onClick={dismiss}>{t("dialog.gotIt")}</button>}
        onClose={dismiss}>
        <div className="session-unavailable-text">
            {reason === "verification" ? <>
                <RefusalHead icon={<BotIcon size={26}/>}>{t("dialog.browserCheckHead")}</RefusalHead>
                <p>{t("dialog.browserCheckWhy")}</p>
                <p>{rich("dialog.browserCheckFix", {host: <code>challenges.cloudflare.com</code>})}</p>
            </> : <p>{t(reason === "rate-limited" ? "auth.tooManyTries" : "support.failure.noSession")}</p>}
        </div>
    </Modal>
}
