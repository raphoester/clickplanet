import {type CSSProperties, useRef} from "react"
import CountryFlag from "@clickplanet/ui/CountryFlag.tsx"
import {HomeIcon} from "@clickplanet/ui/icons.tsx"
import Modal from "@clickplanet/ui/Modal.tsx"
import RankCoin from "@clickplanet/ui/RankCoin.tsx"
import {StatTile, StatTiles} from "@clickplanet/ui/StatTiles.tsx"
import {clockOf, secondsLeft} from "../../domain/clock.ts"
import {fullCountryName} from "../../domain/countries.ts"
import {flagOf, type Match, type NationResult, nationsOf, ordinal, type Result, yourResult} from "../../domain/match.ts"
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

// The result in ClickPlanet's window: the globe behind it takes no click, and the keyboard stays in it. It has no close
// button and Escape leaves it open: Home, Rematch and Play again are the ways out.
export function ResultCard({result, note, rematching, next, now, onRematch, onPlay, onHome}: ResultCardProps) {
    const actions = useRef<HTMLDivElement>(null)
    const winner = flagOf(result, result.winner)
    const title = winner === undefined ? "Match over" : winsTitle(fullCountryName(winner))
    const nations = nationsOf(result)
    const yours = yourResult(result)
    const ownNation = yours === undefined ? undefined : nations.find((nation) => nation.nation === yours.nation)
    const started = next !== undefined && next.phase !== "countdown"
    return (
        <Modal
            className="result"
            closeLabel="Close"
            title={(
                <span className="result-winner" style={{"--letters": title.length} as CSSProperties}>
                    <span className="result-rays" aria-hidden="true"/>
                    {winner !== undefined && <CountryFlag code={winner}/>}
                    <span className="result-winner-name">{title}</span>
                </span>
            )}
            footer={(
                <>
                    <div className="room-actions" ref={actions}>
                        {!started && (
                            <button className="button button-action" disabled={rematching} onClick={onRematch}>
                                Rematch
                                {next !== undefined && ` ${clockOf(secondsLeft(next.countdownEndsAt, now))} · ${humansOf(next)} in`}
                            </button>
                        )}
                        <button className="button button-secondary" onClick={onPlay}>Play again</button>
                    </div>
                    <button type="button" className="icon-button result-home" aria-label="Home" onClick={onHome}>
                        <HomeIcon size={20}/>
                    </button>
                    <NoteLine text={note} anchor={actions}/>
                </>
            )}
        >
            {result.reason === "lastStanding" && <div className="result-reason">Last nation standing</div>}
            {yours !== undefined && ownNation !== undefined && (
                <StatTiles columns={3}>
                    <StatTile label={`of ${result.seats.length}`} value={ordinal(yours.matchRank)}/>
                    <StatTile label="Taken" value={yours.taken}/>
                    <StatTile
                        label={fullCountryName(ownNation.flag)}
                        value={<><CountryFlag code={ownNation.flag}/>{ordinal(ownNation.place)}</>}
                    />
                </StatTiles>
            )}
            <table className="result-table">
                <thead>
                    <tr>
                        <th className="result-place-cell"/>
                        <th/>
                        <th className="result-number">Tiles</th>
                        <th className="result-number">Taken</th>
                    </tr>
                </thead>
                {nations.map((nation) => (
                    <ResultNation key={nation.nation} nation={nation} you={result.you} yours={nation.nation === yours?.nation}/>
                ))}
            </table>
        </Modal>
    )
}

function ResultNation({nation, you, yours}: {nation: NationResult, you?: number, yours: boolean}) {
    return (
        <tbody className={nation.tiles === 0 ? "result-out" : undefined}>
            <tr className="result-nation">
                <td className="result-place-cell"><RankCoin rank={nation.place} you={yours}/></td>
                <td className="result-nation-name"><CountryFlag code={nation.flag}/>{fullCountryName(nation.flag)}</td>
                <td className="result-number">{nation.tiles}</td>
                <td className="result-number">{nation.taken}</td>
            </tr>
            {nation.seats.map((seat) => (
                <tr key={seat.seat} className={seat.seat === you ? "result-player result-player-you" : "result-player"}>
                    <td/>
                    <td className="result-player-name">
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

function humansOf(match: Match): number {
    return match.seats.filter((seat) => !seat.bot).length
}
