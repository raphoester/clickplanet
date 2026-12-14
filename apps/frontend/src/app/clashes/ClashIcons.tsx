import trophy from "./icons/trophy.svg"

// The clash's winner, the 1st country: a trophy in the bonus icons' look (packages/ui BonusIcon), never the organiser's
// crown.
export function WinnerIcon({className}: {className: string}) {
    return <img className={className} src={trophy} alt="" aria-hidden="true" draggable={false}/>
}
