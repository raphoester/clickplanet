import {Fragment} from "react"
import type {Clash} from "../../backends/clashes.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import {teamsOf} from "./clashTeams.ts"
import "./ClashStrip.css"

export type ClashStripProps = {
    clash: Clash
    own: string | undefined
    spots: number
    seats?: boolean
}

export default function ClashStrip({clash, own, spots, seats = false}: ClashStripProps) {
    const teams = teamsOf(clash, own)
    const places = [
        ...teams.map((team) => {
            const taken = t("clashes.seatsTaken", {taken: team.players.length, seats: clash.teamSize})
            return <li key={team.country} className="clash-strip-place" aria-label={`${translator().country(team.country)} ${taken}`}>
                <CountryFlag code={team.country}/>
                {seats && <span className="clash-strip-seats" aria-hidden="true">{taken}</span>}
            </li>
        }),
        ...Array.from({length: spots}, (_, i) => <li key={`open-${i}`} className="clash-strip-place" aria-label={t("clashes.anyCountry")}>
            <span className="clash-strip-open" aria-hidden="true">+</span>
        </li>),
    ]

    return <ul className={seats ? "clash-strip clash-strip--seats" : "clash-strip"}>
        {places.map((place, i) => <Fragment key={place.key}>
            {i > 0 && <li className="clash-strip-vs display" aria-hidden="true">{t("clashes.versus")}</li>}
            {place}
        </Fragment>)}
    </ul>
}
