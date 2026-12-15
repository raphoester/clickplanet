import {useState} from "react"
import type {Clash} from "../../backends/clashes.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import PlayerName from "../nameplates/PlayerName.tsx"
import {WinnerIcon} from "./ClashIcons.tsx"
import {type BattleResult, endedAs, myClash, useClashes} from "./clashesStore.ts"
import {useMinigames} from "../minigames/minigamesStore.ts"
import "./Clashes.css"

// The clash's land on the plane match's end card: who took the tiles, or the settling line until the server tells.
// One card ends the match: the room's result card is only for a player who did not see this one.
export default function ClashStakes() {
    const clash = useClashes(myClash)
    const me = useClashes((state) => state.me)
    const result = useClashes((state) => state.mine === undefined ? undefined : state.results[state.mine])
    const cut = useMinigames((state) => state.cut)
    const closed = useClashes((state) => endedAs(state, cut))
    if (!clash) return null

    return <div className="clash-stakes" role="status" aria-busy={(result === undefined && closed === undefined) || undefined}>
        {closed !== undefined
            ? <p className="clash-closed-why">{t(`clashes.cancelled.${closed}`)}</p>
            : result === undefined
                ? <span className="clash-stakes-wait">{t("clashes.settling")}</span>
                : <Takings clash={clash} result={result} accountId={me}/>}
    </div>
}

// The land of a clash the player only watched: each player's share, none its own, or the settling line until the server
// tells. A clash the player does not sit in leaves the store once over: the card keeps the last one it saw.
export function WatchedStakes({clashId}: {clashId: string}) {
    const listed = useClashes((state) => state.clashes[clashId])
    const result = useClashes((state) => state.results[clashId])
    const [kept, keep] = useState(listed)
    if (listed && listed !== kept) keep(listed)
    const clash = listed ?? kept
    if (!clash) return null

    return <div className="clash-stakes" role="status" aria-busy={result === undefined || undefined}>
        {result === undefined
            ? <span className="clash-stakes-wait">{t("clashes.settling")}</span>
            : <Takings clash={clash} result={result}/>}
    </div>
}

// More players than this and the takings go three to a row under smaller heads: four countries of five then fit the end
// card with no scroll on a phone, a desktop and a phone held sideways (Clashes.css .clash-takings-group--crowd).
const CROWD = 8

// Each country's players under its flag, in the server's ranking: the 1st country, the only one that wins, with the
// trophy and its players' shares, then the others and their losses. Rows of one country never mix with another's.
export function Takings({clash, result, accountId}: {clash: Clash, result: BattleResult, accountId?: string}) {
    const outcomes = new Map(result.outcomes.map((outcome) => [outcome.accountId, outcome]))
    const crowd = clash.players.length > CROWD
    const countries = [...new Set([...result.ranking, ...clash.players.map((player) => player.country)])]
        .filter((country) => clash.players.some((player) => player.country === country))

    return <>
        {countries.map((country, rank) => <section key={country}
                                                   className={crowd ? "clash-takings-group clash-takings-group--crowd" : "clash-takings-group"}>
            <p className={rank === 0 ? "clash-takings-head clash-takings-winner" : "clash-takings-head"}>
                {rank === 0 && <WinnerIcon className="clash-takings-icon"/>}
                <CountryFlag code={country}/>
                <span className="clash-takings-country">{translator().country(country)}</span>
            </p>
            <ul className="clash-takings">
                {clash.players.filter((player) => player.country === country).map((player) => {
                    const outcome = outcomes.get(player.accountId)
                    return <li key={player.accountId}
                               className={player.accountId === accountId ? "clash-takings-player clash-takings-player--mine" : "clash-takings-player"}>
                        <PlayerName accountId={player.accountId} className="clash-takings-name"/>
                        <Delta won={outcome?.won ?? 0} lost={outcome?.lost ?? 0}/>
                    </li>
                })}
            </ul>
        </section>)}
    </>
}

export function Delta({won, lost}: {won: number, lost: number}) {
    if (won === 0 && lost === 0) return <span className="chip">{translator().number(0)}</span>
    return <>
        {won > 0 && <span className="chip chip-gain"><bdi>{translator().number(won, {signDisplay: "always"})}</bdi></span>}
        {lost > 0 && <span className="chip chip-loss"><bdi>{translator().number(-lost, {signDisplay: "always"})}</bdi></span>}
    </>
}
