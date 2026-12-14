import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import PlayerName from "../nameplates/PlayerName.tsx"
import {ClosedRound, Standing} from "../../backends/standings.ts"
import {BATTLE_DEBRIEF, DebriefScreen, PointsRow, pointsRowsOf} from "../../domain/battleBrief.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import RankCoin from "@clickplanet/ui/RankCoin.tsx"
import {SwordsIcon} from "@clickplanet/ui/icons.tsx"
import SwordsArt from "../components/SwordsArt.tsx"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import Moment from "../moment/Moment.tsx"
import MomentMedal from "../moment/MomentMedal.tsx"
import {PlaySound} from "../sound/soundPlayer.ts"
import WornTitle from "../badges/WornTitle.tsx"
import "./Battle.css"

export type BattleDebriefProps = {
    screen: DebriefScreen
    closed: ClosedRound
    countryCode: string
    accountId?: string
    // Another screen follows this one.
    more: boolean
    play: PlaySound
    onClose: () => void
}

export default function BattleDebrief({screen, closed, countryCode, accountId, more, play, onClose}: BattleDebriefProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const [ready, setReady] = useState(false)

    useEffect(() => {
        if (screen === "over") play("title")
        const timer = setTimeout(() => setReady(true), BATTLE_DEBRIEF[screen] * 1000)
        return () => clearTimeout(timer)
    }, [play, screen])

    useModalDialog(dialog, () => {
        if (ready) onClose()
    })

    const head = screen === "over"
        ? t(closed.finale ? "finale.finished" : "battle.finished")
        : screen === "points" ? t("battle.pointsWon") : t("standings.topPlayers")

    return <Moment dialog={dialog}
                   headId={headId}
                   head={head}
                   labelledBy={headId}
                   mood="battle"
                   className="battle-brief"
                   actions={ready && <button type="button" className="button button-action" onClick={onClose}>
                       {more ? t("common.next") : t("battle.toTheGlobe")}
                   </button>}
                   over={screen === "over" && <div className="moment-flash" aria-hidden="true"/>}>
        {screen === "over" && <Over/>}
        {screen === "points" && <Points closed={closed} rows={pointsRowsOf(closed, countryCode)}/>}
        {screen === "players" && <Players players={closed.players} accountId={accountId}/>}
    </Moment>
}

function Over() {
    return <MomentMedal>
        <span className="battle-reveal-disc" aria-hidden="true"><SwordsArt/></span>
    </MomentMedal>
}

function Points({closed, rows}: {closed: ClosedRound, rows: PointsRow[]}) {
    return <>
        {closed.times > 1 && <p className="battle-brief-times">
            <SwordsIcon size={20}/>
            <span>{t("battle.pointsTimes", {times: closed.times})}</span>
        </p>}
        <ol className="battle-brief-list" aria-label={t("battle.pointsWon")}>
            {rows.map((row, i) => <li key={row.countryCode}
                                      className={row.mine ? "moment-row moment-row--mine battle-brief-row" : "moment-row battle-brief-row"}
                                      style={{"--share": row.width, "--enter": i} as CSSProperties}
                                      aria-current={row.mine ? "true" : undefined}>
                <span className="moment-row-rank"><RankCoin rank={row.rank} you={false}/></span>
                <CountryFlag code={row.countryCode}/>
                <span className="moment-row-name">{translator().country(row.countryCode)}</span>
                {closed.times > 1 && <span className="battle-brief-times-of">{t("battle.wonTimes", {points: row.won, times: closed.times})}</span>}
                <span className={row.points > 0 ? "moment-row-value moment-row-value--gain battle-brief-tiles" : "moment-row-value battle-brief-tiles"}>{translator().number(row.points)}</span>
            </li>)}
        </ol>
    </>
}

function Players({players, accountId}: {players: Standing[], accountId?: string}) {
    return <ol className="battle-brief-list" aria-label={t("standings.topPlayers")}>
        {players.map((player, i) => {
            const you = player.accountId === accountId
            return <li key={player.accountId}
                       className={you ? "moment-row moment-row--mine battle-brief-row" : "moment-row battle-brief-row"}
                       style={{"--enter": i} as CSSProperties}
                       aria-current={you ? "true" : undefined}>
                <span className="moment-row-rank"><RankCoin rank={player.rank} you={false}/></span>
                <span className="battle-brief-flag" role="img" aria-label={translator().country(player.countryCode)}>
                    <CountryFlag code={player.countryCode}/>
                </span>
                <PlayerName accountId={player.accountId} className="moment-row-name battle-brief-player"/>
                <WornTitle accountId={player.accountId} size={18}/>
                <span className="moment-row-value battle-brief-tiles">{translator().number(player.tiles)}</span>
            </li>
        })}
    </ol>
}
