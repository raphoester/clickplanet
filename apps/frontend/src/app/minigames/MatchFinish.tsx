import {useEffect, useId, useRef, type CSSProperties, type ReactNode} from "react"
import RankCoin from "@clickplanet/ui/RankCoin.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {t, translator} from "../../i18n/page.ts"
import Art from "../art/Art.tsx"
import CountryFlag from "../components/CountryFlag.tsx"
import Moment from "../moment/Moment.tsx"
import MomentMedal from "../moment/MomentMedal.tsx"
import "./MatchFinish.css"

const CONFETTI = ["var(--gold)", "var(--xp)", "var(--alert)", "var(--action)", "var(--text)", "var(--pumpkin)"]

type Place = {
    country: string
    me: boolean
    colour: string
    amount: number
    score: string
    detail?: string
    tie?: string
}

type FinishProps = {
    won: boolean
    watching?: boolean
    title?: string
    places: Place[]
    record?: {selected: string, select: (country: string) => void}
    armed: boolean
    onDone: () => void
    replay?: {again: () => void, maps: () => void}
    children?: ReactNode
}

function Wing() {
    return <svg viewBox="0 0 106 88" aria-hidden="true">
        <path d="M101 26Q44 21 5 5Q6 24 24 35L17 35Q21 52 41 59L34 60Q47 82 91 81Z"
              fill="var(--pumpkin)" stroke="var(--ink)" strokeWidth="8" strokeLinejoin="round"/>
        <path d="M101 26Q44 21 5 5Q12 30 55 38L17 35Q23 50 61 57L34 60Q56 74 93 73Z" fill="var(--gold)"/>
        <path d="M8 9Q47 24 96 27L91 34Q30 24 8 9M24 37L74 43Q39 44 24 37M44 62L77 61Q65 67 44 62" fill="var(--gold-light)"/>
        <path d="M21 33L73 41L32 32M39 57L74 59L47 55" stroke="var(--ink)" strokeWidth="3" strokeLinejoin="round"/>
    </svg>
}

function Champion({country}: {country: string}) {
    return <MomentMedal sparks={CONFETTI} className="finish-medal">
        <span className="finish-crest" aria-hidden="true">
            <Wing/>
            <Wing/>
            <CountryFlag code={country}/>
            <Art name="crown" className="finish-crown"/>
        </span>
    </MomentMedal>
}

// Two halves meet on impact, split, and leave the player's place visible.
function Defeat({rank}: {rank: number}) {
    return <div className="finish-broken" aria-hidden="true">
        <svg viewBox="0 0 200 126" fill="var(--coins)" stroke="var(--ink)" strokeWidth="6" strokeLinejoin="round">
            <g className="finish-shard">
                <path d="M92 6L34 16L38 64L49 92L76 112L95 119L81 84L101 68L76 44Z"/>
                <path d="M84 13L41 21L44 54L50 31L75 24Z" fill="var(--coins-light)" stroke="none"/>
                <path d="M44 56L54 88L83 105L62 80Z" fill="var(--coins-shade)" stroke="none"/>
                <path d="M22 30L4 18L13 43L25 46ZM24 77L9 87L31 89Z"/>
            </g>
            <g className="finish-shard">
                <path d="M107 6L164 16L160 62L149 91L119 112L110 119L96 86L116 68L91 43Z"/>
                <path d="M112 13L157 21L152 54L146 31L109 24Z" fill="var(--coins-light)" stroke="none"/>
                <path d="M154 56L144 88L115 105L136 80Z" fill="var(--coins-shade)" stroke="none"/>
                <path d="M174 51L194 39L182 63L173 65ZM177 15L186 6L189 18Z"/>
            </g>
        </svg>
        <bdi className="display">{t("standings.rankNumber", {rank})}</bdi>
    </div>
}

// The order and tiebreakers come from each game's final standings. Selecting a
// souvenir changes only its detail, never the champion or the celebration.
export default function MatchFinish({won, watching, title, places, record, armed, onDone, replay, children}: FinishProps) {
    const panel = useRef<HTMLDivElement>(null)
    const headId = useId()
    const wonHere = won && !watching && title === undefined && places.length > 0
    const rank = places.findIndex(place => place.me) + 1
    const lostHere = !wonHere && !watching && title === undefined && rank > 0
    const heading = title ?? t(watching ? "battleTest.matchOver" : wonHere ? "battleTest.victory" : "battleTest.defeat")
    useModalDialog(panel, () => { if (armed) onDone() })
    // Announce the outcome before the first selectable country or replay.
    useEffect(() => {
        panel.current?.focus({preventScroll: true})
    }, [])

    return <Moment dialog={panel} headId={headId} labelledBy={headId} head={heading}
                   className={["match-finish", record && "fc-result", lostHere && "finish-defeat"].filter(Boolean).join(" ")}
                   mood={wonHere ? "default" : "quiet"}
                   stacked={!!replay}
                   actions={<>
                       {replay && <button className="button button-action" type="button" disabled={!armed} onClick={replay.again}>{t("loopTest.again")}</button>}
                       {replay && <button className="button button-secondary" type="button" disabled={!armed} onClick={replay.maps}>{t("loopTest.maps")}</button>}
                       <button className={replay ? "button button-secondary" : "button button-action"} type="button" disabled={!armed} onClick={onDone}>
                           {t("battleTest.back")}
                       </button>
                   </>}>
        {wonHere && <Champion country={places[0].country}/>}
        {lostHere && <Defeat rank={rank}/>}
        <div className="finish-summary">
            <ol className="finish-places">
                {places.map(({country, me, colour, score, amount, detail, tie}, i) => {
                    const row = <>
                        <span className="moment-row-rank"><RankCoin rank={i + 1} you={false}/></span>
                        <CountryFlag code={country}/>
                        <span className="finish-team">
                            <span className="moment-row-name">{translator().country(country)}</span>
                            <span className="finish-track" aria-hidden="true">
                                <span style={{width: `${amount * 100}%`, backgroundColor: colour}}/>
                            </span>
                        </span>
                        <span className="finish-total">
                            <bdi className="moment-row-value">{score}</bdi>
                            {detail && <span>{detail}</span>}
                        </span>
                    </>
                    const name = me ? "moment-row moment-row--mine" : "moment-row"
                    return <li key={country} style={{"--place": i} as CSSProperties}>
                        {record
                            ? <button className={name} type="button" aria-pressed={record.selected === country} onClick={() => record.select(country)}>{row}</button>
                            : <div className={name}>{row}</div>}
                        {tie && <p>{tie}</p>}
                    </li>
                })}
            </ol>
            {children}
        </div>
    </Moment>
}
