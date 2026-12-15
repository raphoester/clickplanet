import type {ClashGame} from "../../backends/clashes.ts"
import {t} from "../../i18n/page.ts"
import {GAME_LOOKS} from "./clashGames.ts"

export default function ClashGameTag({game}: {game: ClashGame}) {
    const look = GAME_LOOKS[game]
    return <span className={`clash-game-tag clash-game-tag--${game}`}>
        <img className="clash-game-tag-icon" src={look.icon} draggable={false} alt="" aria-hidden="true"/>
        <span className="clash-game-tag-name">{t(look.name)}</span>
    </span>
}
