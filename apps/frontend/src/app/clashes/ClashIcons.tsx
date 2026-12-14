import drag from "./icons/drag.svg"
import guns from "./icons/guns.svg"
import trophy from "./icons/trophy.svg"

// The clash's winner, the 1st country: a trophy in the bonus icons' look (packages/ui BonusIcon), never the organiser's
// crown.
export function WinnerIcon({className}: {className: string}) {
    return <img className={className} src={trophy} alt="" aria-hidden="true" draggable={false}/>
}

// Steering: the front guide's glove (viewer/tapPointer.ts HAND) with a drag's arc, in the bonus icons' look.
export function DragIcon({className}: {className: string}) {
    return <img className={className} src={drag} alt="" aria-hidden="true" draggable={false}/>
}

// The guns, which fire on their own: the match's tracers (minigames/plane/stage.ts, a gold bar in an ink outline) in
// the bonus icons' look.
export function GunsIcon({className}: {className: string}) {
    return <img className={className} src={guns} alt="" aria-hidden="true" draggable={false}/>
}
