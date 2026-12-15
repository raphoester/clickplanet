import {ArtName, PICTURES} from "./pictures.ts"
import "./Art.css"

// The game's drawn symbols, in the hand of the bonus icons. Each is centred in its own square, so a row aligns the box.
export default function Art({name, size, className}: {name: ArtName, size?: number, className?: string}) {
    return <img className={className ? `art ${className}` : "art"}
                src={PICTURES[name]}
                alt=""
                width={size}
                height={size}
                draggable={false}/>
}
