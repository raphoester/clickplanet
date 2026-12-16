import type {ClashGame} from "../../backends/clashes.ts"
import type {Key} from "../../i18n/translator.ts"
import planeClip from "./clash-dogfight.mp4"
import planeStill from "./clash-dogfight.jpg"
import loopClip from "./clash-loop.mp4"
import loopStill from "./clash-loop.jpg"
import flagClip from "./clash-flag.mp4"
import flagStill from "./clash-flag.jpg"
import planeIcon from "./icons/game-plane.svg"
import loopIcon from "./icons/game-loop.svg"
import flagIcon from "./icons/game-flag.svg"

export type GameLook = {name: Key, clip: string, still: string, icon: string}

export const GAME_LOOKS: Record<ClashGame, GameLook> = {
    plane: {name: "clashes.game.plane", clip: planeClip, still: planeStill, icon: planeIcon},
    loop: {name: "clashes.game.loop", clip: loopClip, still: loopStill, icon: loopIcon},
    flag: {name: "clashes.game.flag", clip: flagClip, still: flagStill, icon: flagIcon},
}
