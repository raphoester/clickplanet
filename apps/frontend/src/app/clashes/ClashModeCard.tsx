import {useState} from "react"
import Modal from "@clickplanet/ui/Modal.tsx"
import type {ClashGame} from "../../backends/clashes.ts"
import {FIRE_DURATION, GUST_DURATION} from "../../backends/flag.ts"
import {t} from "../../i18n/page.ts"
import Art from "../art/Art.tsx"
import {BombIcon, LoopIcon} from "../minigames/plane/PlaneIcons.tsx"
import {CutIcon, DragIcon, GunsIcon, WinnerIcon} from "./ClashIcons.tsx"
import ClashGameTag from "./ClashGameTag.tsx"
import {useClashes} from "./clashesStore.ts"
import {GAME_LOOKS} from "./clashGames.ts"
import blaster from "./icons/flag-blaster.svg"
import "./ClashModeCard.css"

export type ClashModeCardProps = {game: ClashGame, games?: readonly ClashGame[], onClose: () => void, onGotIt: () => void}

export default function ClashModeCard({game: first, games, onClose, onGotIt}: ClashModeCardProps) {
    const rules = useClashes((state) => state.rules)
    const [game, setGame] = useState(first)
    const tag = games && games.length > 1 ? <GameSwitch games={games} picked={game} onPick={setGame}/> : <ClashGameTag game={game}/>
    const look = GAME_LOOKS[game]
    return <Modal title={<span className="clash-mode-head"><span className="clash-mode-title">{t("clashes.name")}</span>{tag}</span>}
                  className={`clash-mode clash-mode--${game}`}
                  closeLabel={t("common.close")}
                  onClose={onClose}
                  footer={<button type="button" className="button button-action display" onClick={onGotIt}>{t("clashes.modeGotIt")}</button>}>
        <video key={game} className="clash-mode-clip" src={look.clip} poster={look.still} autoPlay muted loop playsInline preload="auto" aria-hidden="true"/>
        <ol className="clash-mode-steps">
            <li><span className="clash-mode-icon"><span className="clash-tile clash-tile--big"/></span>{t("clashes.modeStepBet")}</li>
            <Goal game={game}/>
            <li><span className="clash-mode-icon"><WinnerIcon className="clash-mode-svg"/></span>{t("clashes.modeStepWin")}</li>
        </ol>
        {rules && <p className="clash-mode-open">{t("clashes.modeOpen", {level: rules.organiserLevel, percent: rules.regionSharePercent})}</p>}
        <ul className="clash-mode-controls">
            <li><span className="clash-mode-key"><DragIcon className="clash-mode-svg"/></span>{t(game === "flag" ? "clashes.modeFlagSteal" : "clashes.modeSteer")}</li>
            <Controls game={game}/>
        </ul>
    </Modal>
}

function Goal({game}: {game: ClashGame}) {
    switch (game) {
        case "plane":
            return <li><span className="clash-mode-icon"><BombIcon className="clash-mode-svg"/></span>{t("clashes.modeStepFight")}</li>
        case "loop":
            return <li><span className="clash-mode-icon"><LoopIcon className="clash-mode-svg"/></span>{t("clashes.modeStepLoop")}</li>
        case "flag":
            return <li><span className="clash-mode-icon"><Art name="flag" className="clash-mode-svg"/></span>{t("clashes.modeStepFlag")}</li>
    }
}

function Controls({game}: {game: ClashGame}) {
    switch (game) {
        case "plane":
            return <>
                <li><span className="clash-mode-key"><GunsIcon className="clash-mode-svg"/></span>{t("clashes.modeGuns")}</li>
                <li><span className="clash-mode-key clash-mode-key--bomb"><BombIcon className="clash-mode-svg"/></span>{t("clashes.modeBomb")}</li>
                <li><span className="clash-mode-key clash-mode-key--loop"><LoopIcon className="clash-mode-svg"/></span>{t("clashes.modeLoop")}</li>
            </>
        case "loop":
            return <>
                <li><span className="clash-mode-key"><LoopIcon className="clash-mode-svg"/></span>{t("clashes.modeLoopClose")}</li>
                <li><span className="clash-mode-key"><CutIcon className="clash-mode-svg"/></span>{t("clashes.modeLoopCut")}</li>
            </>
        case "flag":
            return <>
                <li><span className="clash-mode-key"><Art name="clock" className="clash-mode-svg"/></span>{t("clashes.modeFlagBoost", {seconds: GUST_DURATION})}</li>
                <li><span className="clash-mode-key"><Art name="swords" className="clash-mode-svg"/></span>{t("clashes.modeFlagDefend")}</li>
                <li><span className="clash-mode-key"><img className="clash-mode-svg" src={blaster} alt="" draggable={false}/></span>{t("clashes.modeFlagFire", {seconds: FIRE_DURATION})}</li>
            </>
    }
}

function GameSwitch({games, picked, onPick}: {games: readonly ClashGame[], picked: ClashGame, onPick: (game: ClashGame) => void}) {
    return <span className="segments clash-mode-switch" role="radiogroup" aria-label={t("clashes.game.pick")}>
        {games.map((game) => <button key={game}
                                     type="button"
                                     role="radio"
                                     aria-checked={game === picked}
                                     className="segment clash-mode-choice"
                                     onClick={() => onPick(game)}>
            <img className="clash-game-tag-icon" src={GAME_LOOKS[game].icon} draggable={false} alt="" aria-hidden="true"/>
            <span className="clash-mode-choice-name">{t(GAME_LOOKS[game].name)}</span>
        </button>)}
    </span>
}
