import {PlayerTitle} from "../../backends/progression.ts"
import TitleEmblem from "../titles/TitleEmblem.tsx"

const NO_TITLE: PlayerTitle = {id: "", name: ""}

// Where a signed player wears a title, a guest shows a blank medal, locked.
export default function GuestMedal({size}: {size: number}) {
    return <TitleEmblem title={NO_TITLE} size={size} locked/>
}
