import Modal from "@clickplanet/ui/Modal.tsx"
import {CrownIcon} from "@clickplanet/ui/icons.tsx"
import {t} from "../../i18n/page.ts"
import {BombIcon, LoopIcon} from "../minigames/plane/PlaneIcons.tsx"
import {HAND} from "../viewer/tapPointer.ts"
import clip from "./clash-dogfight.mp4"
import "./ClashModeCard.css"

export type ClashModeCardProps = {onClose: () => void}

// The clash's mode, before a player's first one and from the place's "?": its minigame playing, three steps, the
// controls. The clip is the real plane battle at a phone's size; it loads only while the card shows.
export default function ClashModeCard({onClose}: ClashModeCardProps) {
    return <Modal title={<span className="clash-mode-title">{t("lobbies.name")}</span>}
                  className="clash-mode"
                  closeLabel={t("common.close")}
                  onClose={onClose}
                  footer={<button type="button" className="button button-action display" onClick={onClose}>{t("lobbies.modeGotIt")}</button>}>
        <p className="clash-mode-name"><span className="chip">{t("lobbies.modeName")}</span></p>
        <video className="clash-mode-clip" src={clip} autoPlay muted loop playsInline preload="auto" aria-hidden="true"/>
        <ol className="clash-mode-steps">
            <li><span className="clash-mode-icon"><span className="clash-tile clash-tile--big"/></span>{t("lobbies.modeStepBet")}</li>
            <li><span className="clash-mode-icon"><BombIcon className="clash-mode-svg"/></span>{t("lobbies.modeStepFight")}</li>
            <li><span className="clash-mode-icon clash-mode-icon--gold"><CrownIcon/></span>{t("lobbies.modeStepWin")}</li>
        </ol>
        <ul className="clash-mode-controls">
            <li><Glove/>{t("lobbies.modeSteer")}</li>
            <li><BombIcon className="clash-mode-svg"/>{t("lobbies.modeBomb")}</li>
            <li><LoopIcon className="clash-mode-svg"/>{t("lobbies.modeLoop")}</li>
        </ul>
    </Modal>
}

// The front guide's glove (viewer/tapPointer.ts), drawn still.
function Glove() {
    const shapes = HAND.shapes.map(({x, y, width, height, r}) => <rect key={`${x},${y}`} x={x} y={y} width={width} height={height} rx={r}/>)
    return <svg viewBox={`0 0 ${HAND.width} ${HAND.height}`} className="clash-mode-svg" aria-hidden="true">
        <g className="tap-pointer-outline" strokeWidth={HAND.outline}>{shapes}<path d={HAND.thumb}/></g>
        <g className="tap-pointer-glove">{shapes}<path d={HAND.thumb}/></g>
        <g className="tap-pointer-creases" strokeWidth={HAND.crease}>{HAND.creases.map((d) => <path key={d} d={d}/>)}</g>
    </svg>
}
