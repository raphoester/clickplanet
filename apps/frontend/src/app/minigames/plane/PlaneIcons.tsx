import bomb from "./bomb.svg"
import loop from "./loop.svg"

// The plane match's two buttons, drawn the same on its field and on the clash's mode card: pictures in the bonus
// icons' look (packages/ui BonusIcon), an aerial bomb so it is never the round bonus bomb.
export function BombIcon({className}: {className: string}) {
    return <img className={className} src={bomb} alt="" aria-hidden="true" draggable={false}/>
}

export function LoopIcon({className}: {className: string}) {
    return <img className={className} src={loop} alt="" aria-hidden="true" draggable={false}/>
}
