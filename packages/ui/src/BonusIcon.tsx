import refill from "./bonus/refill.svg"
import spreadClicks from "./bonus/spreadClicks.svg"
import shields from "./bonus/shields.svg"
import encloseClicks from "./bonus/encloseClicks.svg"
import bomb from "./bonus/bomb.svg"
import virus from "./bonus/virus.svg"
import mine from "./bonus/mine.svg"
import trap from "./bonus/trap.svg"
import rally from "./bonus/rally.svg"
import "./BonusIcon.css"

const artwork = {refill, spreadClicks, shields, encloseClicks, bomb, virus, mine, trap, rally}
export type BonusKind = keyof typeof artwork

export default function BonusIcon({kind}: { kind: BonusKind }) {
    return <img className="bonus-icon" src={artwork[kind]} alt="" draggable={false}/>
}
