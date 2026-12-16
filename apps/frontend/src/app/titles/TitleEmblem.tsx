import {CSSProperties, ReactNode} from "react"
import {PlayerTitle} from "../../backends/progression.ts"
import {t} from "../../i18n/page.ts"
import {PICTURES} from "../art/pictures.ts"
import {metalOf, pictureOf, seasonOf} from "./titleArt.ts"
import "./Titles.css"

export type TitleEmblemProps = {
    title: PlayerTitle
    size: number
    locked?: boolean
}

// A picture, not drawn in the page: a chat shows hundreds. Only the words a build cannot know are drawn over it: the
// season's number, and the first letter of a title with no picture.
export default function TitleEmblem({title, size, locked = false}: TitleEmblemProps) {
    const season = seasonOf(title)
    const picture = pictureOf(title, size)
    return <span className={locked ? "title-emblem title-emblem-locked" : "title-emblem"}
                 data-metal={season || !picture.known ? undefined : metalOf(title)}
                 data-pin={size <= 24 || undefined}
                 style={{"--emblem": `${size}px`} as CSSProperties}
                 aria-hidden="true">
        <img className="title-emblem-picture" src={picture.url} alt="" draggable={false}/>
        {season && <Word x={50} y={94} size={19}>{t("title.seasonLetter")}{season}</Word>}
        {!picture.known && <Word x={50} y={67} size={48}>{title.name.slice(0, 1)}</Word>}
        {locked && <img className="title-emblem-padlock" src={PICTURES.padlock} alt="" draggable={false}/>}
    </span>
}

function Word({x, y, size, children}: {x: number, y: number, size: number, children: ReactNode}) {
    return <svg className="title-emblem-word" viewBox="-8.5 -6.5 117 117">
        <text x={x} y={y} fontSize={size} textAnchor="middle">{children}</text>
    </svg>
}
