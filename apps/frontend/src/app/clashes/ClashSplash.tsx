import {useEffect, useRef, useState} from "react"
import {createPortal} from "react-dom"
import type {Clash} from "../../backends/clashes.ts"
import {t, translator} from "../../i18n/page.ts"
import CountryFlag from "../components/CountryFlag.tsx"
import type {PlaySound} from "../sound/soundPlayer.ts"
import type {BoardGround} from "../viewer/globe.ts"
import {regionName} from "./clashDoor.ts"
import {teamsOf} from "./clashTeams.ts"
import "../titles/TitleUnlocked.css"
import "./ClashRoom.css"
import "./ClashSplash.css"

export type ClashSplashProps = {
    clash: Clash & {startsAt: number}
    ground?: BoardGround
    accountId?: string
    play?: PlaySound
}

// "Clash!" stays this long after the start, while the globe dives into the region.
export const GO_MS = 1_400
// The count shows its last numbers only.
const COUNT_FROM = 3

// The lock's tease, as BattleReveal opens a battle: the flags slam in face to face, the region and the pot, a count
// to the start, then "Clash!" while the globe dives. It holds no button and catches no pointer: it is a moment.
export default function ClashSplash({clash, ground, accountId, play}: ClashSplashProps) {
    const [now, setNow] = useState(() => Date.now())
    const left = clash.startsAt - now
    const gone = left <= -GO_MS

    useEffect(() => {
        if (gone) return
        const timer = window.setInterval(() => setNow(Date.now()), 100)
        return () => window.clearInterval(timer)
    }, [gone])

    const number = left > 0 ? Math.ceil(left / 1000) : 0
    const counting = number > 0 && number <= COUNT_FROM
    const going = left <= 0
    useSplashSounds(gone ? undefined : number, play)

    if (gone) return null
    const own = clash.players.find((player) => player.accountId === accountId)?.country
    const teams = teamsOf(clash, own)
    const many = teams.length > 2
    const cells = teams.map((team, i) => <div key={team.country} className={`clash-splash-side clash-splash-side--${i % 2 === 0 ? "home" : "away"}`}>
        <CountryFlag code={team.country}/>
        <span className="clash-splash-name">{translator().country(team.country)}</span>
    </div>)
    const vs = (key: string) => <span key={key} className="clash-splash-vs" aria-hidden="true">{t("clashes.versus")}</span>
    const pot = clash.players.reduce((sum, player) => sum + player.bet.count, 0)

    return createPortal(
        <div className={going ? "clash-splash clash-splash--go" : "clash-splash"} role="status" aria-live="assertive">
            <div className="clash-splash-play">
                <div className={many ? "clash-splash-stage clash-splash-stage--many" : "clash-splash-stage"}>
                    {many
                        ? <div className="clash-splash-face clash-splash-face--many">{cells.flatMap((cell, i) => i === 0 ? [cell] : [vs(`vs-${i}`), cell])}</div>
                        : <div className="clash-splash-face clash-splash-face--two">{cells[0]}{vs("vs")}{cells[1]}</div>}
                    <p className="clash-splash-region">{regionName(ground, clash.board, clash.province) ?? t("clashes.name")}</p>
                    <p className="clash-splash-pot">
                        <span className="clash-tile clash-tile--big" aria-hidden="true"/>
                        {translator().number(pot)}
                        <span className="clash-splash-pot-label">{t("clashes.potLabel", {count: pot})}</span>
                    </p>
                    <div className="clash-splash-count">
                        {counting && <span key={number} className="clash-splash-number">{translator().number(number)}</span>}
                    </div>
                </div>
                {going && <div className="clash-splash-start">
                    <span className="clash-splash-rays" aria-hidden="true"/>
                    <span className="clash-splash-go" style={{"--letters": Array.from(t("clashes.go")).length} as React.CSSProperties}>{t("clashes.go")}</span>
                </div>}
            </div>
            {going && <div className="clash-splash-flash" aria-hidden="true"/>}
        </div>,
        document.body,
    )
}

// A thump as the flags land, a tick on each number, and the start's own sound.
function useSplashSounds(number: number | undefined, play: PlaySound | undefined) {
    const was = useRef<number>()
    useEffect(() => {
        const before = was.current
        was.current = number
        if (number === undefined || !play || number === before) return
        if (before === undefined) play("clashSlam")
        if (number === 0) play("clashGo")
        else if (number <= COUNT_FROM) play("clashTick")
    }, [number, play])
}
