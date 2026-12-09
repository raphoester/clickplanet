import type {CSSProperties, ReactNode} from "react"
import {clockOf, secondsLeft} from "../../domain/clock.ts"
import {countryName, fullCountryName} from "../../domain/countries.ts"
import {flagOf, type Match, type NationResult, nationsOf, ordinal, type Result, yourResult} from "../../domain/match.ts"
import {HomeIcon} from "../components/icons.tsx"
import {Flag} from "../Flag.tsx"
import {NoteLine} from "../NoteLine.tsx"

export type ResultCardProps = {
    result: Result
    note?: string
    // A Rematch call is on its way.
    rematching: boolean
    // The room's next match, once someone pressed Rematch: its lobby, or its match playing.
    next?: Match
    now: number
    onRematch: () => void
    onPlay: () => void
    onHome: () => void
}

// The result's title, the winner's name in it.
function winsTitle(nation: string): string {
    return `${nation} wins`
}

export function ResultCard({result, note, rematching, next, now, onRematch, onPlay, onHome}: ResultCardProps) {
    const winner = flagOf(result, result.winner)
    // The whole name: the title goes on two lines for a long one, where the catalogue cuts it ("Liechtenst...").
    const title = winner === undefined ? "" : winsTitle(fullCountryName(winner))
    const nations = nationsOf(result)
    const yours = yourResult(result)
    const ownNation = yours === undefined ? undefined : nations.find((nation) => nation.nation === yours.nation)
    const started = next !== undefined && next.phase !== "countdown"
    return (
        <div className="overlay result-overlay">
            <div className="result panel">
                <button type="button" className="icon-button result-home" aria-label="Home" onClick={onHome}>
                    <HomeIcon size={20}/>
                </button>
                {winner !== undefined && (
                    <div className="result-hero">
                        <div className="result-rays" aria-hidden="true"/>
                        <h2 className="result-winner" style={{"--letters": title.length} as CSSProperties}>
                            <Flag code={winner} height="cap"/>
                            <span className="result-winner-name">{title}</span>
                        </h2>
                        {result.reason === "lastStanding" && <div className="result-reason">Last nation standing</div>}
                    </div>
                )}
                {yours !== undefined && ownNation !== undefined && (
                    <div className={`result-you panel-box${ownNation.place === 1 ? " result-you-won" : ""}`}>
                        <ResultStat label={`of ${result.seats.length}`}>{ordinal(yours.matchRank)}</ResultStat>
                        <ResultStat label="taken">{yours.taken}</ResultStat>
                        <ResultStat label={countryName(ownNation.flag)}>
                            <Flag code={ownNation.flag} height="cap"/>{ordinal(ownNation.place)}
                        </ResultStat>
                    </div>
                )}
                <div className="result-scroll">
                    <table className="result-table">
                        <thead>
                            <tr>
                                <th className="result-place-cell"/>
                                <th className="result-flag-cell"/>
                                <th/>
                                <th className="result-number">Tiles</th>
                                <th className="result-number">Taken</th>
                            </tr>
                        </thead>
                        {nations.map((nation) => <ResultNation key={nation.nation} nation={nation} you={result.you}/>)}
                    </table>
                </div>
                <div className="room-actions">
                    {!started && (
                        <button className="button button-action" disabled={rematching} onClick={onRematch}>
                            Rematch
                            {next !== undefined && ` ${clockOf(secondsLeft(next.countdownEndsAt, now))} · ${humansOf(next)} in`}
                        </button>
                    )}
                    <button className="button" onClick={onPlay}>Play again</button>
                </div>
                <NoteLine text={note}/>
            </div>
        </div>
    )
}

function ResultStat({label, children}: {label: string, children: ReactNode}) {
    return (
        <div className="result-stat">
            <span className="result-stat-value">{children}</span>
            <span className="result-stat-label">{label}</span>
        </div>
    )
}

function ResultNation({nation, you}: {nation: NationResult, you?: number}) {
    return (
        <tbody className={nation.tiles === 0 ? "result-out" : undefined}>
            <tr className="result-nation">
                <td className="result-place-cell"><PlaceCoin place={nation.place}/></td>
                <td className="result-flag-cell"><Flag code={nation.flag} height={18} width={28}/></td>
                <td className="result-nation-name">{countryName(nation.flag)}</td>
                <td className="result-number">{nation.tiles}</td>
                <td className="result-number">{nation.taken}</td>
            </tr>
            {nation.seats.map((seat) => (
                <tr key={seat.seat} className={seat.seat === you ? "result-player result-player-you" : "result-player"}>
                    <td/>
                    <td className="result-player-name" colSpan={2}>
                        <span className="result-name">{seat.name}</span>
                        {seat.bot && <span className="result-bot">bot</span>}
                    </td>
                    <td/>
                    <td className="result-number">{seat.taken}</td>
                </tr>
            ))}
        </tbody>
    )
}

function PlaceCoin({place}: {place: number}) {
    if (place <= 3) return <span className={`coin coin-${place}`}>{place}</span>
    return <span className="result-place">{place}</span>
}

function humansOf(match: Match): number {
    return match.seats.filter((seat) => !seat.bot).length
}
