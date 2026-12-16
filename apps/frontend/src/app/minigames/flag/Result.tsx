import {useEffect, useState, type ReactNode} from "react"
import CountryFlag from "../../components/CountryFlag.tsx"
import MatchFinish from "../MatchFinish.tsx"
import {DownloadIcon} from "@clickplanet/ui/icons.tsx"
import type {Standing} from "../../../backends/minigames.ts"
import {t, translator} from "../../../i18n/page.ts"
import {deliveriesOffered, deliverShare} from "../../share/deliverShare.ts"
import {BACK_ARM_MS} from "../plane/PlaneScreen.tsx"
import {recordImage} from "./record.ts"
import type {Arena} from "./round.ts"
import {lengthOf, seconds} from "./score.ts"

function tieLine([a, b]: Standing[]) {
    if (!b || a.tiles !== b.tiles) return
    if (a.kills !== b.kills) return t("flagChase.byRun")
    if (a.deaths !== b.deaths) return t("flagChase.byBlocks")
    return t("flagChase.byDraw")
}

type ResultProps = {
    arena: Arena
    standings: Standing[]
    own?: number
    title?: string
    stakes?: ReactNode
    onDone: () => void
    onClose?: () => void
    onAgain?: () => void
}

export default function Result({arena, standings, own, title, stakes, onDone, onAgain, onClose}: ResultProps) {
    const [armed, setArmed] = useState(false)
    const {setup: {teams}} = arena
    const winner = standings[0].country
    const me = own === undefined ? undefined : teams[own]
    const won = winner === me
    const tie = tieLine(standings)
    const [choice, setChoice] = useState(() => {
        if (own !== undefined && standings.find((s) => s.country === me)?.flagTrail?.length) return own
        return teams.indexOf(winner)
    })
    const result = standings.find((s) => s.country === teams[choice])!
    const trail = result.flagTrail
    const [file, setFile] = useState<File>()
    const [failed, setFailed] = useState(false)
    const [saved, setSaved] = useState(false)
    const sheet = deliveriesOffered().includes("sheet")
    const tr = translator()

    useEffect(() => {
        let delay = 0
        const idle = new AbortController()
        const wait = () => {
            clearTimeout(delay)
            delay = window.setTimeout(() => {
                setArmed(true)
                idle.abort()
            }, BACK_ARM_MS)
        }
        wait()
        window.addEventListener("pointerdown", wait, {capture: true, signal: idle.signal})
        return () => {
            idle.abort()
            clearTimeout(delay)
        }
    }, [])

    useEffect(() => {
        if (!armed) return
        const back = (event: KeyboardEvent) => {
            if (event.key !== "Escape") return
            event.preventDefault()
            event.stopImmediatePropagation()
            onDone()
        }
        window.addEventListener("keydown", back, true)
        return () => window.removeEventListener("keydown", back, true)
    }, [armed, onDone])

    useEffect(() => {
        let stopped = false
        setFile(undefined)
        setSaved(false)
        setFailed(false)
        if (!trail?.length || title) return
        const labels = {
            title: t("clashes.game.flag"),
            country: tr.country(result.country),
            province: arena.name,
            duration: seconds(result.kills, 2),
            length: lengthOf(trail, arena.province.unit),
            interceptions: t("flagChase.blocks", {count: result.deaths}),
        }
        void recordImage(arena.province, arena.setup, {team: choice, trail}, labels).then((blob) => {
            if (!stopped) setFile(new File([blob], "clickplanet-flag-chase.png", {type: "image/png"}))
        }, () => {
            if (!stopped) setFailed(true)
        })
        return () => { stopped = true }
    }, [trail, choice, arena, title, result.country, result.deaths, result.kills, tr])

    const share = () => {
        if (!file) return
        void deliverShare(sheet ? "sheet" : "download", file, t("clashes.game.flag")).then((outcome) => {
            setSaved(outcome === "downloaded")
        }, () => setFailed(true))
    }
    const precision = standings.some((s, i) => i > 0 && s.tiles !== standings[i - 1].tiles
        && seconds(s.tiles, 1) === seconds(standings[i - 1].tiles, 1)) ? 2 : 1

    const places = standings.map((standing) => ({
        country: standing.country,
        me: me === standing.country,
        colour: arena.colours[teams.indexOf(standing.country)],
        amount: standing.tiles / Math.max(1, standings[0].tiles),
        score: seconds(standing.tiles, precision),
    }))
    return <MatchFinish won={won} watching={!me} title={title} places={places} armed={armed}
                        record={{selected: result.country, select: (country) => setChoice(teams.indexOf(country))}}
                        onDone={onClose ?? onDone} replay={onAgain && {again: onAgain, maps: onDone}}>
        {tie && <p>{tie}</p>}
        {!title && <div className="fc-record">
            <CountryFlag code={result.country}/>
            <div>
                <span>{t("flagChase.best")}</span>
                <strong>{seconds(result.kills, 2)} {!!trail?.length && <> · {lengthOf(trail, arena.province.unit)}</>}</strong>
                <span>{t("flagChase.blocks", {count: result.deaths})}</span>
            </div>
            {file && <button className="button button-secondary button-mini" type="button" onClick={share}>
                {!sheet && <DownloadIcon/>}{t(sheet ? "common.share" : saved ? "share.downloaded" : "share.download")}
            </button>}
        </div>}
        {failed && <p role="alert">{t("share.pictureFailed")}</p>}
        {stakes}
    </MatchFinish>
}
