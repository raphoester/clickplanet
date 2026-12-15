import Modal from "@clickplanet/ui/Modal.tsx"
import {t} from "../../i18n/page.ts"
import {BombIcon, LoopIcon} from "../minigames/plane/PlaneIcons.tsx"
import clip from "./clash-dogfight.mp4"
import {DragIcon, GunsIcon, WinnerIcon} from "./ClashIcons.tsx"
import {useClashes} from "./clashesStore.ts"
import "./ClashModeCard.css"

export type ClashModeCardProps = {onClose: () => void, onGotIt: () => void}

export default function ClashModeCard({onClose, onGotIt}: ClashModeCardProps) {
    const rules = useClashes((state) => state.rules)
    return <Modal title={<span className="clash-mode-title">{t("clashes.name")}</span>}
                  className="clash-mode"
                  closeLabel={t("common.close")}
                  onClose={onClose}
                  footer={<button type="button" className="button button-action display" onClick={onGotIt}>{t("clashes.modeGotIt")}</button>}>
        <video className="clash-mode-clip" src={clip} autoPlay muted loop playsInline preload="auto" aria-hidden="true"/>
        <ol className="clash-mode-steps">
            <li><span className="clash-mode-icon"><span className="clash-tile clash-tile--big"/></span>{t("clashes.modeStepBet")}</li>
            <li><span className="clash-mode-icon"><BombIcon className="clash-mode-svg"/></span>{t("clashes.modeStepFight")}</li>
            <li><span className="clash-mode-icon"><WinnerIcon className="clash-mode-svg"/></span>{t("clashes.modeStepWin")}</li>
        </ol>
        {rules && <p className="clash-mode-open">{t("clashes.modeOpen", {level: rules.organiserLevel, percent: rules.regionSharePercent})}</p>}
        <ul className="clash-mode-controls">
            <li><span className="clash-mode-key"><DragIcon className="clash-mode-svg"/></span>{t("clashes.modeSteer")}</li>
            <li><span className="clash-mode-key"><GunsIcon className="clash-mode-svg"/></span>{t("clashes.modeGuns")}</li>
            <li><span className="clash-mode-key clash-mode-key--bomb"><BombIcon className="clash-mode-svg"/></span>{t("clashes.modeBomb")}</li>
            <li><span className="clash-mode-key clash-mode-key--loop"><LoopIcon className="clash-mode-svg"/></span>{t("clashes.modeLoop")}</li>
        </ul>
    </Modal>
}
