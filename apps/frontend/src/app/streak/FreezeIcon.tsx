import freeze from "./freeze.svg"

export default function FreezeIcon({size}: {size?: number}) {
    return <img className="freeze-icon" src={freeze} alt="" draggable={false} width={size} height={size}/>
}
