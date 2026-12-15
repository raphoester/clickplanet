import {PlayerTitle} from "../../backends/progression.ts"
import {colorOf, metalOf} from "./titleArt.ts"
import "./Titles.css"

export default function TitleName({title, className}: {title: PlayerTitle, className: string}) {
    return <span className={className} style={{color: colorOf(title)}}>{title.name}</span>
}

// Rank text is already localized alongside these decorative stars. A standalone title has no track.
export function RankStars({title}: {title: PlayerTitle}) {
    const rank = title.rank
    if (!rank) return null

    return <span className="title-stars" aria-hidden="true"
                 style={{color: metalOf(title) === "max" ? "var(--title-gold)" : colorOf(title)}}>
        {Array.from({length: rank.count}, (_, i) =>
            <svg key={i} className={i < rank.number ? undefined : "title-star-off"} viewBox="-12 -12 24 24">
                <path fill="currentColor" d="M0-10 3-3.5 10-3 5 2 6 9 0 5.7-6 9-5 2-10-3-3-3.5Z"/>
            </svg>)}
    </span>
}
