import {CSSProperties, useId} from "react"
import {CountryTiles, TakesByCountry} from "../../backends/progression.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import Fold from "../components/Fold.tsx"
import {Key} from "../../i18n/translator.ts"
import {t, translator} from "../../i18n/page.ts"
import "./PlayerTakesByCountry.css"

const FOUGHT_FOR: Key = "player.foughtFor"
const FOUGHT_AGAINST: Key = "player.foughtAgainst"
const FLAGS_IN_SUMMARY = 3

export default function PlayerTakesByCountry({playsFor, playsAgainst}: TakesByCountry) {
    if (playsFor.length === 0 && playsAgainst.length === 0) return null

    return <div className="player-takes-by-country">
        <Countries heading={t(FOUGHT_FOR)} countries={playsFor}/>
        <Countries heading={t(FOUGHT_AGAINST)} countries={playsAgainst}/>
    </div>
}

export function TakesByCountryFolds({playsFor, playsAgainst}: TakesByCountry) {
    return <>
        <CountriesFold title={t(FOUGHT_FOR)} countries={playsFor}/>
        <CountriesFold title={t(FOUGHT_AGAINST)} countries={playsAgainst}/>
    </>
}

function Countries({heading, countries}: {heading: string, countries: CountryTiles[]}) {
    const headingId = useId()
    if (countries.length === 0) return null

    return <section className="panel-box player-countries" aria-labelledby={headingId}>
        <h3 id={headingId} className="player-countries-heading">{heading}</h3>
        <CountryList countries={countries}/>
    </section>
}

function CountriesFold({title, countries}: {title: string, countries: CountryTiles[]}) {
    if (countries.length === 0) return null

    const summary = <span className="player-countries-summary">
        <span className="player-countries-flags">
            {countries.slice(0, FLAGS_IN_SUMMARY).map(({countryCode}) => <CountryFlag key={countryCode} code={countryCode}/>)}
        </span>
        <span className="chip">{translator().number(countries.length)}</span>
    </span>

    return <Fold title={title} summary={summary} summaryLabel={t("player.countries", {count: countries.length})}>
        <div className="panel-box player-countries">
            <CountryList countries={countries}/>
        </div>
    </Fold>
}

export function CountryList({countries}: {countries: CountryTiles[]}) {
    const most = Math.max(...countries.map((country) => country.tiles))
    return <ol className="player-countries-list">
        {countries.map(({countryCode, tiles}) => {
            const name = translator().country(countryCode)
            return <li key={countryCode} className="player-countries-row">
                <span className="player-countries-line">
                    <CountryFlag code={countryCode}/>
                    <span className="player-countries-name" title={name}>{name}</span>
                    <span className="player-countries-tiles">{translator().number(tiles)}</span>
                </span>
                <span className="bar player-countries-bar" aria-hidden="true"
                      style={{"--bar-value": tiles / most} as CSSProperties}>
                    <span className="bar-fill"/>
                </span>
            </li>
        })}
    </ol>
}
