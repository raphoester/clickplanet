import {useId} from "react"
import {PlayerTitle} from "../../backends/progression.ts"
import TitleEmblem from "./TitleEmblem.tsx"
import {rankLine} from "./titleArt.ts"
import "./Titles.css"

export default function TitleBadge({title, size = 20}: {title?: PlayerTitle, size?: number}) {
    const description = useId()
    if (!title) return null

    const rank = rankLine(title)
    return <span className="title-badge" role="img" aria-label={title.name} aria-describedby={rank ? description : undefined}
                 title={rank ? `${title.name} · ${rank}` : title.name}>
        <TitleEmblem title={title} size={size}/>
        {rank && <span id={description} hidden>{rank}</span>}
    </span>
}
