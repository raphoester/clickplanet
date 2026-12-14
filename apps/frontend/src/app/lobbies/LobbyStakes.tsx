import {t, translator} from "../../i18n/page.ts"
import {myLobby, useLobbies} from "./lobbiesStore.ts"
import "./Lobbies.css"

// The lobby's land on the plane battle's end card: the caller's tiles won or lost, or the settling line until the
// server tells them. One card ends the battle: the room's ranking card is only for a player who did not see this one.
export default function LobbyStakes() {
    const lobby = useLobbies(myLobby)
    const me = useLobbies((state) => state.me)
    const result = useLobbies((state) => state.mine === undefined ? undefined : state.results[state.mine])
    if (!lobby) return null
    const mine = result?.outcomes.find((outcome) => outcome.accountId === me)

    return <p className="lobby-stakes" role="status" aria-busy={result === undefined || undefined}>
        {result === undefined
            ? <span className="lobby-stakes-wait">{t("lobbies.settling")}</span>
            : <>
                <span className="lobby-stakes-label">{t("lobbies.land")}</span>
                {mine && (mine.won > 0 || mine.lost > 0)
                    ? <Delta won={mine.won} lost={mine.lost}/>
                    : <span className="chip">{t("lobbies.tilesBet", {count: 0})}</span>}
            </>}
    </p>
}

export function Delta({won, lost}: {won: number, lost: number}) {
    return <>
        {won > 0 && <span className="chip chip-gain">{`+${translator().number(won)}`}</span>}
        {lost > 0 && <span className="chip chip-loss">{`−${translator().number(lost)}`}</span>}
    </>
}
