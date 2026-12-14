import Modal from "./Modal.tsx";
import RefusalHead from "./RefusalHead.tsx";
import {ShieldIcon} from "@clickplanet/ui/icons.tsx";
import {useRefusedClicks} from "../clicks/refusedClicksStore.ts";
import {t} from "../../i18n/page.ts";
import "./VPNBlockedModal.css"

export default function VPNBlockedModal() {
    const blocked = useRefusedClicks((refused) => refused.vpnBlocked)
    const dismiss = useRefusedClicks((refused) => refused.dismissVPNBlocked)
    if (!blocked) return null

    return <Modal
        title={t("dialog.vpnTitle")}
        footer={<button type="button" className="button button-action" onClick={dismiss}>{t("dialog.gotIt")}</button>}
        onClose={dismiss}>
        <div className="vpn-blocked-text">
            <RefusalHead icon={<ShieldIcon size={26}/>}>{t("dialog.vpnHead")}</RefusalHead>
            <p>{t("dialog.vpnWhy")}</p>
            <p>{t("dialog.vpnFix")}</p>
        </div>
    </Modal>
}
