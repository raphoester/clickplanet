import {t} from "../../i18n/page.ts"
import Art from "../art/Art.tsx"
import {ArtName} from "../art/pictures.ts"

// What a season is, the same every day: no battle is promised here, since the schedule decides them.
export default function SeasonFacts() {
    return <ul className="season-facts">
        <Fact art="ground" name={t("season.winTheDay")} text={t("season.winTheDayRule")}/>
        <Fact art="trophy" name={t("season.win")} text={t("season.winRule")}/>
        <Fact art="medal" name={t("season.titles")} text={t("season.titlesRule")}/>
    </ul>
}

export function Fact({art, name, text}: {art: ArtName, name: string, text: string}) {
    return <li className="season-fact">
        <Art name={art} size={40}/>
        <span className="season-fact-body">
            <span className="season-fact-name">{name}</span>
            <span className="season-fact-text">{text}</span>
        </span>
    </li>
}
