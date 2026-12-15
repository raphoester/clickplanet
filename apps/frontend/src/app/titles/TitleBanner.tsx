import {PlayerTitle} from "../../backends/progression.ts"
import TitleEmblem from "./TitleEmblem.tsx"
import TitleName, {RankStars} from "./TitleName.tsx"
import {rankLine} from "./titleArt.ts"
import "./Titles.css"

export type TitleBannerProps = {
    title: PlayerTitle
    compact?: boolean
}

export default function TitleBanner({title, compact = false}: TitleBannerProps) {
    const line = rankLine(title)

    return <div className={`panel-box title-banner${compact ? " title-banner-compact" : ""}`}>
        <TitleEmblem title={title} size={compact ? 52 : 72}/>
        <div className="title-banner-text">
            <RankStars title={title}/>
            <TitleName className="title-banner-name" title={title}/>
            {line && <div className="title-banner-rank">{line}</div>}
        </div>
    </div>
}
