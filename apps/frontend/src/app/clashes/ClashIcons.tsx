import cut from "./icons/cut.svg"
import drag from "./icons/drag.svg"
import guns from "./icons/guns.svg"
import trophy from "./icons/trophy.svg"

export function WinnerIcon({className}: {className: string}) {
    return <img className={className} src={trophy} alt="" aria-hidden="true" draggable={false}/>
}

export function DragIcon({className}: {className: string}) {
    return <img className={className} src={drag} alt="" aria-hidden="true" draggable={false}/>
}

export function GunsIcon({className}: {className: string}) {
    return <img className={className} src={guns} alt="" aria-hidden="true" draggable={false}/>
}

export function CutIcon({className}: {className: string}) {
    return <img className={className} src={cut} alt="" aria-hidden="true" draggable={false}/>
}
