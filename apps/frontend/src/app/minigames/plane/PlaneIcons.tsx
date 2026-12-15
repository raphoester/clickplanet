import bomb from "./bomb.svg"
import loop from "./loop.svg"

export function BombIcon({className}: {className: string}) {
    return <img className={className} src={bomb} alt="" aria-hidden="true" draggable={false}/>
}

export function LoopIcon({className}: {className: string}) {
    return <img className={className} src={loop} alt="" aria-hidden="true" draggable={false}/>
}
