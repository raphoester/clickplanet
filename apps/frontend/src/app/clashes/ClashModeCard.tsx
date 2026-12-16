import {type KeyboardEvent, type ReactNode, useState} from "react"
import Modal from "@clickplanet/ui/Modal.tsx"
import type {ClashGame, ClashRules} from "../../backends/clashes.ts"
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
    const switchable = games !== undefined && games.length > 1
    const tag = switchable ? <GameSwitch games={games} picked={game} onPick={setGame}/> : <ClashGameTag game={game}/>
    return <Modal title={<span className="clash-mode-head"><span className="clash-mode-title">{t("clashes.name")}</span>{tag}</span>}
                  className="clash-mode"
                  closeLabel={t("common.close")}
                  onClose={onClose}
                  footer={<button type="button" className="button button-action display" onClick={onGotIt}>{t("clashes.modeGotIt")}</button>}>
        <div className="clash-mode-stack">
            {(switchable ? games : [game]).map((each) => <Panel key={each} game={each} picked={each === game} rules={rules}/>)}
        </div>
    </Modal>
}

function Panel({game, picked, rules}: {game: ClashGame, picked: boolean, rules: ClashRules | undefined}) {
    const look = GAME_LOOKS[game]
    return <div className="clash-mode-panel" aria-hidden={!picked || undefined} {...(!picked && {inert: ""})}>
        {picked
            ? <video className="clash-mode-clip" src={look.clip} poster={look.still} autoPlay muted loop playsInline preload="auto" aria-hidden="true"/>
            : <div className="clash-mode-clip"/>}
        <ol className="clash-mode-steps">
            <li><span className="clash-mode-icon"><span className="clash-tile clash-tile--big"/></span>{t("clashes.modeStepBet")}</li>
            <Goal game={game}/>
            <li><span className="clash-mode-icon"><WinnerIcon className="clash-mode-svg"/></span>{t("clashes.modeStepWin")}</li>
        </ol>
        {rules && <p className="clash-mode-open">{t("clashes.modeOpen", {level: rules.organiserLevel, percent: rules.regionSharePercent})}</p>}
        <ul className="clash-mode-controls">
            <Control icon={<DragIcon className="clash-mode-svg"/>}>{t("clashes.modeSteer")}</Control>
            <Controls game={game}/>
        </ul>
    </div>
}

function Control({icon, look, children}: {icon: ReactNode, look?: "bomb" | "loop", children: ReactNode}) {
    return <li>
        <span className={look ? `clash-mode-key clash-mode-key--${look}` : "clash-mode-key"}>{icon}</span>
        <span className="clash-mode-says">{children}</span>
    </li>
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
                <Control icon={<GunsIcon className="clash-mode-svg"/>}>{t("clashes.modeGuns")}</Control>
                <Control icon={<BombIcon className="clash-mode-svg"/>} look="bomb">{t("clashes.modeBombDoes")}</Control>
                <Control icon={<LoopIcon className="clash-mode-svg"/>} look="loop">{t("clashes.modeLoopDoes")}</Control>
            </>
        case "loop":
            return <>
                <Control icon={<LoopIcon className="clash-mode-svg"/>}>{t("clashes.modeLoopClose")}</Control>
                <Control icon={<CutIcon className="clash-mode-svg"/>}>{t("clashes.modeLoopCut")}</Control>
            </>
        case "flag":
            return <>
                <Control icon={<Art name="flag" className="clash-mode-svg"/>}>{t("clashes.modeFlagGrab")}</Control>
                <Control icon={<Art name="swords" className="clash-mode-svg"/>}>{t("clashes.modeFlagRam")}</Control>
                <Control icon={<img className="clash-mode-svg" src={blaster} alt="" draggable={false}/>}>{t("clashes.modeFlagBonus")}</Control>
            </>
    }
}

function GameSwitch({games, picked, onPick}: {games: readonly ClashGame[], picked: ClashGame, onPick: (game: ClashGame) => void}) {
    const pick = (game: ClashGame, button: HTMLElement | null | undefined) => {
        onPick(game)
        button?.focus()
    }
    const onKeyDown = (event: KeyboardEvent<HTMLElement>) => {
        const step = STEPS[event.key]
        if (step === undefined) return
        event.preventDefault()
        const flip = /Left|Right/.test(event.key) && getComputedStyle(event.currentTarget).direction === "rtl"
        const dir = flip ? -step : step
        const next = (games.indexOf(picked) + dir + games.length) % games.length
        pick(games[next], event.currentTarget.parentElement?.querySelectorAll<HTMLElement>("[role=radio]")[next])
    }
    return <span className="segments clash-mode-switch" role="radiogroup" aria-label={t("clashes.game.pick")}>
        {games.map((game) => <button key={game}
                                     type="button"
                                     role="radio"
                                     aria-checked={game === picked}
                                     tabIndex={game === picked ? 0 : -1}
                                     onKeyDown={onKeyDown}
                                     className="segment clash-mode-choice"
                                     onClick={(event) => pick(game, event.currentTarget)}>
            <img className="clash-game-tag-icon" src={GAME_LOOKS[game].icon} draggable={false} alt="" aria-hidden="true"/>
            <span className="clash-mode-choice-name">{t(GAME_LOOKS[game].name)}</span>
        </button>)}
    </span>
}

const STEPS: Record<string, number> = {ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1}
