import {useEffect, useRef, useState} from "react"
import {createPortal} from "react-dom"
import Choices from "@clickplanet/ui/Choices.tsx"
import CountryFlag from "@clickplanet/ui/CountryFlag.tsx"
import {ChevronIcon, CloseIcon, InfoIcon, PlayIcon} from "@clickplanet/ui/icons.tsx"
import {t, translator} from "../../../i18n/page.ts"
import {provinceNamesOf} from "../../../i18n/load.ts"
import Art from "../../art/Art.tsx"
import {useCompact} from "../../compact.ts"
import {flagCatalog} from "../../flags/flagsStore.ts"
import {boardOf} from "../../viewer/boards.ts"
import {CHOICES, provinceFor} from "../loop/province.ts"
import {LEVELS, type Level} from "../loop/tuning.ts"
import {loadWorld} from "../loop/world.ts"
import {useMinigames} from "../minigamesStore.ts"
import {FIRE_DURATION, FLAG_DENSITY, FLAG_RULES, GUST_DURATION, PLAYERS_PER_FLAG, flagCount} from "./types.ts"
import FlagScreen from "./FlagScreen.tsx"
import "./flag.css"
import "../MinigameLayer.css"

export type FlagLayerProps = {country: string, sleep: (asleep: boolean) => void}

const TEST_BOARD = boardOf("earth-2")

export default function FlagLayer({country, sleep}: FlagLayerProps) {
    const [open, setOpen] = useState(false)
    const online = useMinigames((state) => Boolean(state.match || state.cut || Object.values(state.rooms).some((r) => r?.seated)))
    const globe = useRef(sleep)
    globe.current = sleep
    const active = open && !online
    useEffect(() => {
        if (online) setOpen(false)
    }, [online])

    useEffect(() => {
        if (!active) return
        const root = document.getElementById("root")
        if (!root) return
        root.inert = true
        root.classList.add("minigame-asleep")
        const pause = globe.current
        pause(true)
        return () => {
            pause(false)
            if (useMinigames.getState().match) return
            root.inert = false
            root.classList.remove("minigame-asleep")
        }
    }, [active])

    if (online) return null
    if (!active) return <div className="minigame-entry fc-entry">
        <button type="button" className="button button-secondary minigame-button" onClick={() => setOpen(true)}>{t("clashes.game.flag")}</button>
    </div>
    return createPortal(<div className="minigame-match shown">
        <Practice country={country} onClose={() => setOpen(false)}/>
    </div>, document.body)
}

function Practice({country, onClose}: {country: string, onClose: () => void}) {
    const compact = useCompact()
    const [names, setNames] = useState<Record<string, string>>({})
    const [region, setRegion] = useState(0)
    const [countries, setCountries] = useState(2)
    const [size, setSize] = useState(2)
    const [playersPerFlag, setPlayersPerFlag] = useState(PLAYERS_PER_FLAG)
    const [level, setLevel] = useState<Level>("normal")
    const [round, setRound] = useState(0)
    const [session, setSession] = useState<ReturnType<typeof practice> | undefined>()
    const world = useRef<ReturnType<typeof loadWorld>>()

    useEffect(() => {
        const ctrl = new AbortController()
        provinceNamesOf(TEST_BOARD, translator().language, ctrl.signal)
            .then((found) => setNames({...found.english, ...found.own}), () => undefined)
        return () => ctrl.abort()
    }, [])

    function practice() {
        const choice = CHOICES[region]
        const teams = [...new Set([flagCatalog().knows(country) ? country : "fr", "de", "jp", "br", "gb"])].slice(0, countries)
        const teamOf = teams.flatMap((_, i) => Array<number>(size).fill(i))
        return {
            name: names[String(choice.id)] ?? choice.name,
            setup: {teams, teamOf, rules: FLAG_RULES, level, playersPerFlag},
            load: async () => {
                world.current ??= loadWorld(TEST_BOARD).catch((error: unknown) => {
                    world.current = undefined
                    throw error
                })
                return provinceFor(await world.current, choice, teamOf.length, FLAG_DENSITY)
            },
        }
    }

    useEffect(() => {
        if (session) return
        const key = (e: KeyboardEvent) => {
            if (e.key === "Escape") onClose()
        }
        window.addEventListener("keydown", key)
        return () => window.removeEventListener("keydown", key)
    }, [onClose, session])

    if (session) return <FlagScreen key={round} solo={session} onAgain={() => setRound((r) => r + 1)}
                                    onDone={() => setSession(undefined)} onClose={onClose}/>

    return <div className="fc-menu">
        <button type="button" className="icon-button fc-quit" onClick={onClose} aria-label={t("battleTest.back")}><CloseIcon/></button>
        <div className="fc-lobby panel">
            <div className="fc-brief">
                <div className="fc-cover">
                    <h1>{t("clashes.game.flag")}</h1>
                </div>
                <details className="fc-instructions" open={!compact}>
                    <summary tabIndex={0}><InfoIcon/>{t("clashes.modeStepFlag")}<ChevronIcon/></summary>
                    <ol className="fc-rules">
                        <li>{t("clashes.modeFlagSteal")}</li>
                        <li>{t("clashes.modeFlagBoost", {seconds: GUST_DURATION})}</li>
                        <li>{t("clashes.modeFlagDefend")}</li>
                        <li>{t("clashes.modeFlagFire", {seconds: FIRE_DURATION})}</li>
                    </ol>
                </details>
            </div>
            <div className="fc-options">
                <h2>{t("flagChase.solo")}</h2>
                <div className="fc-maps" role="group" aria-label={t("clashes.region")}>
                    {CHOICES.map((choice, i) => <button key={choice.id} type="button" aria-pressed={i === region}
                        className={i === region ? "panel-box panel-box-picked" : "panel-box"} onClick={() => setRegion(i)}>
                        <CountryFlag code={choice.country}/> {names[String(choice.id)] ?? choice.name}
                    </button>)}
                </div>
                <Count label={t("standings.countries")} choices={[2, 3, 4]} picked={countries} onPick={setCountries}/>
                <Count label={t("clashes.playersPerCountry")} choices={[1, 2, 3, 4, 5]} picked={size} onPick={setSize}/>
                <Count label={t("flagChase.perFlag")} choices={[4, 5, 6, 7, 8]} picked={playersPerFlag} onPick={setPlayersPerFlag}
                       flags={flagCount(countries * size, playersPerFlag)}/>
                <Choices<Level> label={t("flagChase.difficulty")} picked={level} onPick={setLevel}
                                options={LEVELS.map(value => ({value, label: t(`flagChase.${value}`)}))}/>
                <button className="button button-action display fc-play" type="button" onClick={() => setSession(practice())}>
                    <PlayIcon/> {t("loopTest.play")}
                </button>
            </div>
        </div>
    </div>
}

type CountProps = {label: string, choices: number[], picked: number, onPick: (value: number) => void, flags?: number}

function Count({label, choices, picked, onPick, flags}: CountProps) {
    return <div className="fc-count">
        <div className="menu-label">{label}
            {flags && <span className="fc-flag-total" role="status"><Art name="flag" size={18}/>{translator().number(flags)}</span>}
        </div>
        <div className="segments" role="group" aria-label={label}>
            {choices.map((n) => <button key={n} type="button" className="segment" aria-pressed={n === picked}
                                       onClick={() => onPick(n)}>{translator().number(n)}</button>)}
        </div>
    </div>
}
