import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import {t} from "../../i18n/page.ts"
import "./LobbyChatHint.css"

export default function LobbyChatHint({onDismiss}: {onDismiss: () => void}) {
    return <div className="lobby-chat-hint">
        <span role="status">{t("clashes.chatLobbyHint")}</span>
        <button type="button" className="icon-button" aria-label={t("common.close")} onClick={onDismiss}><CloseIcon/></button>
    </div>
}
