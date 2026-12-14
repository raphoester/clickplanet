import type {Clash} from "../../backends/clashes.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import PlayerName from "../nameplates/PlayerName.tsx"
import {WinnerIcon} from "./ClashIcons.tsx"
import {type BattleResult, myClash, useClashes} from "./clashesStore.ts"
import "./Clashes.css"

// The clash's land on the plane match's end card: who took the tiles, or the settling line until the server tells.
// One card ends the match: the room's result card is only for a player who did not see this one.
export default function ClashStakes() {
    const clash = useClashes(myClash)
    const me = useClashes((state) => state.me)
    const result = useClashes((state) => state.mine === undefined ? undefined : state.results[state.mine])
    if (!clash) return null

    return <div className="clash-stakes" role="status" aria-busy={result === undefined || undefined}>
        {result === undefined
            ? <span className="clash-stakes-wait">{t("clashes.settling")}</span>
            : <Takings clash={clash} result={result} accountId={me}/>}
    </div>
}

// The 1st country, the only one that wins, then each player's tiles: a winner's share, every other player's loss.
export function Takings({clash, result, accountId}: {clash: Clash, result: BattleResult, accountId?: string}) {
    const winner = result.ranking[0]
    const outcomes = new Map(result.outcomes.map((outcome) => [outcome.accountId, outcome]))
    const players = [...clash.players].sort((a, b) => Number(b.country === winner) - Number(a.country === winner))

    return <>
        {winner && <p className="clash-takings-winner">
            <WinnerIcon className="clash-takings-icon"/>
            <CountryFlag code={winner}/>
            <span className="clash-takings-country">{translator().country(winner)}</span>
        </p>}
        <ul className="clash-takings">
            {players.map((player) => {
                const outcome = outcomes.get(player.accountId)
                return <li key={player.accountId}
                           className={player.accountId === accountId ? "clash-takings-player clash-takings-player--mine" : "clash-takings-player"}>
                    <PlayerName accountId={player.accountId} className="clash-takings-name"/>
                    <Delta won={outcome?.won ?? 0} lost={outcome?.lost ?? 0}/>
                </li>
            })}
        </ul>
    </>
}

export function Delta({won, lost}: {won: number, lost: number}) {
    if (won === 0 && lost === 0) return <span className="chip">{translator().number(0)}</span>
    return <>
        {won > 0 && <span className="chip chip-gain">{`+${translator().number(won)}`}</span>}
        {lost > 0 && <span className="chip chip-loss">{`−${translator().number(lost)}`}</span>}
    </>
}
