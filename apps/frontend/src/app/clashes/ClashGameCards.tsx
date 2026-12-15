import {useId} from "react"
import type {ClashGame} from "../../backends/clashes.ts"
import {t} from "../../i18n/page.ts"
import {GAME_LOOKS} from "./clashGames.ts"

export default function ClashGameCards({games, picked, onPick}: {
    games: readonly ClashGame[], picked: ClashGame, onPick: (game: ClashGame) => void
}) {
    const label = useId()
    return <div className="clash-field">
        <span className="menu-label" id={label}>{t("clashes.game.pick")}</span>
        <div className="clash-games" role="radiogroup" aria-labelledby={label}>
            {games.map((game) => {
                const look = GAME_LOOKS[game]
                const chosen = game === picked
                return <button key={game}
                               type="button"
                               role="radio"
                               aria-checked={chosen}
                               className={chosen ? "clash-game panel-box halftone panel-box-picked" : "clash-game panel-box halftone"}
                               onClick={() => onPick(game)}>
                    <video className="clash-game-clip" src={look.clip} poster={look.still} autoPlay muted loop playsInline
                           preload="metadata" aria-hidden="true"/>
                    <span className="clash-game-name panel-box-name display">{t(look.name)}</span>
                </button>
            })}
        </div>
    </div>
}
