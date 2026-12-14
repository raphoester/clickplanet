import {t, translator} from "../../i18n/page.ts"
import {myClash, useClashes} from "./clashesStore.ts"
import "./Clashes.css"

// The clash's land on the plane match's end card: the caller's tiles won or lost, or the settling line until the
// server tells them. One card ends the match: the room's ranking card is only for a player who did not see this one.
export default function ClashStakes() {
    const clash = useClashes(myClash)
    const me = useClashes((state) => state.me)
    const result = useClashes((state) => state.mine === undefined ? undefined : state.results[state.mine])
    if (!clash) return null
    const mine = result?.outcomes.find((outcome) => outcome.accountId === me)

    return <p className="clash-stakes" role="status" aria-busy={result === undefined || undefined}>
        {result === undefined
            ? <span className="clash-stakes-wait">{t("clashes.settling")}</span>
            : <>
                <span className="clash-stakes-label">{t("clashes.land")}</span>
                {mine && (mine.won > 0 || mine.lost > 0)
                    ? <Delta won={mine.won} lost={mine.lost}/>
                    : <span className="chip">{t("clashes.tilesBet", {count: 0})}</span>}
            </>}
    </p>
}

export function Delta({won, lost}: {won: number, lost: number}) {
    return <>
        {won > 0 && <span className="chip chip-gain">{`+${translator().number(won)}`}</span>}
        {lost > 0 && <span className="chip chip-loss">{`−${translator().number(lost)}`}</span>}
    </>
}
