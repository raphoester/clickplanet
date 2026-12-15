import {useCallback, useEffect, useRef, useState} from "react"
import Choices from "@clickplanet/ui/Choices.tsx"
import CountryFlag from "@clickplanet/ui/CountryFlag.tsx"
import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import {t, translator} from "../../../i18n/page.ts"
import {provinceNamesOf} from "../../../i18n/load.ts"
import {boardOf} from "../../viewer/boards.ts"
import {useSoundSettings} from "../../sound/soundSettingsStore.ts"
import {CHOICES} from "./province.ts"
import {sounds} from "./sounds.ts"
import {type CutCost, DEFAULT_KNOBS, type Knobs, type Level, LEVELS, loadKnobs, nextRound, roundSoFar, saveKnobs} from "./tuning.ts"
import {BattleView, preloadGlobe, releaseGlobe, type Hud, type RoundResult, startRound} from "./view.ts"

type Screen = "menu" | "play"

const SIZES = {Small: "loopTest.small", Medium: "loopTest.medium", Big: "loopTest.big"} as const

export default function LoopScreen({flag, onLeave}: {flag?: string, onLeave: () => void}) {
    const [saved, setSaved] = useState<Knobs>(loadKnobs)
    const knobs = flag ? {...saved, flag} : saved
    const [screen, setScreen] = useState<Screen>("menu")
    const [round, setRound] = useState(roundSoFar)
    const [game, setGame] = useState(0)
    const [tuning, setTuning] = useState(false)
    const [names, setNames] = useState<Record<string, string>>({})
    const enabled = useSoundSettings((store) => store.settings.enabled)

    useEffect(() => {
        preloadGlobe()
        return releaseGlobe
    }, [])

    useEffect(() => {
        const stop = new AbortController()
        provinceNamesOf(boardOf("earth-2"), translator().language, stop.signal)
            .then((found) => setNames({...found.english, ...found.own}), () => undefined)
        return () => stop.abort()
    }, [])

    const change = (next: Partial<Knobs>) => {
        const knobsNext = {...saved, ...next}
        setSaved(knobsNext)
        saveKnobs(knobsNext)
    }

    const play = () => {
        sounds.unlock()
        setRound(nextRound())
        setGame((g) => g + 1)
        setScreen("play")
    }

    const toggleSound = () => {
        const {settings, setSettings} = useSoundSettings.getState()
        setSettings({...settings, enabled: !settings.enabled})
        if (!settings.enabled) sounds.unlock()
    }

    return <div className="loop-app">
        {screen === "menu" && <Menu knobs={knobs} round={round} names={names} onPick={(province) => change({province})} onPlay={play}/>}
        {screen === "play" && <Round key={game} knobs={knobs} round={round} paused={tuning} onAgain={play} onMenu={() => setScreen("menu")} onLeave={onLeave}/>}
        <div className="loop-corner">
            <button className="icon-button" type="button" aria-label={t(enabled ? "loopTest.soundOff" : "loopTest.soundOn")} onClick={toggleSound}>
                <SpeakerIcon muted={!enabled}/>
            </button>
            <button className="icon-button" type="button" aria-label="Tuning" onClick={() => setTuning(true)}>
                <SettingsIcon/>
            </button>
            <button className="icon-button" type="button" aria-label={t("battleTest.back")} onClick={onLeave}>
                <CloseIcon size={22}/>
            </button>
        </div>
        {tuning && <Tuning knobs={knobs} ownFlag={flag !== undefined} onChange={change} onClose={() => setTuning(false)}/>}
    </div>
}

function Menu({knobs, round, names, onPick, onPlay}: {knobs: Knobs, round: number, names: Record<string, string>, onPick: (province: number) => void, onPlay: () => void}) {
    return <div className="loop-menu">
        <div className="loop-title">
            <span className="loop-kicker">{t("loopTest.round", {round: round + 1})}</span>
            <h1>{t("loopTest.button")}</h1>
        </div>
        <div className="loop-maps">
            {CHOICES.map((province, i) =>
                <button key={province.id} type="button"
                        className={i === knobs.province ? "loop-map panel-box loop-map--on" : "loop-map panel-box"}
                        onClick={() => onPick(i)}>
                    <span className="loop-map-size">{t(SIZES[province.size])}</span>
                    <span className="loop-map-name"><CountryFlag code={province.country}/> {names[String(province.id)] ?? province.name}</span>
                    <span className="loop-map-tiles">{t("loopTest.tiles", {count: province.tiles})}</span>
                </button>)}
        </div>
        <button className="button button-action loop-play" type="button" onClick={onPlay}>{t("loopTest.play")}</button>
        <p className="loop-line">{t("loopTest.hint")}</p>
    </div>
}

function Round({knobs, round, paused, onAgain, onMenu, onLeave}: {knobs: Knobs, round: number, paused: boolean, onAgain: () => void, onMenu: () => void, onLeave: () => void}) {
    const host = useRef<HTMLDivElement>(null)
    const top = useRef<HTMLCanvasElement>(null)
    const map = useRef<HTMLCanvasElement>(null)
    const view = useRef<BattleView | null>(null)
    const [hud, setHud] = useState<Hud | null>(null)
    const [colours, setColours] = useState<string[]>([])
    const [codes, setCodes] = useState<string[]>([])
    const [result, setResult] = useState<RoundResult | null>(null)
    const [failure, setFailure] = useState<string | null>(null)

    const onEnd = useCallback((r: RoundResult) => setResult(r), [])

    useEffect(() => {
        let disposed = false
        if (!host.current || !top.current || !map.current) return
        startRound(host.current, top.current, map.current, knobs, setHud, onEnd).then((v) => {
            if (disposed) {
                v.dispose()
                return
            }
            try {
                view.current = v
                setColours(v.colours)
                setCodes(v.battle.players.map((p) => p.code))
                v.start()
            } catch (error) {
                setFailure(String(error))
            }
        }, (error) => setFailure(String(error)))
        return () => {
            disposed = true
            view.current?.dispose()
            view.current = null
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [])

    useEffect(() => view.current?.setPaused(paused), [paused])
    useEffect(() => view.current?.setLevel(knobs.level), [knobs.level])

    const shares = hud?.shares ?? []
    const mine = shares[0] ?? 0
    const leader = shares.length > 0 && mine >= Math.max(...shares)
    return <div className="loop-round" ref={host}>
        <canvas className="loop-layer loop-layer-top" ref={top}/>
        <canvas className={result ? "loop-minimap loop-minimap--hidden" : "loop-minimap"} ref={map}/>
        {failure && <div className="loop-failure panel">{failure}</div>}
        {hud && !result && <div className="loop-hud">
            <div className="loop-hud-row">
                <div className={leader ? "loop-mine loop-mine--lead" : "loop-mine"}>
                    <CountryFlag code={knobs.flag}/>
                    <span>{percentOf(mine)}</span>
                </div>
                <div className={hud.seconds < 10 ? "loop-clock loop-clock--late" : "loop-clock"}>{clockOf(hud.seconds)}</div>
            </div>
            <div className="loop-share-bar">
                {shares.map((share, i) => <span key={i} style={{width: `${share * 100}%`, background: colours[i]}}/>)}
            </div>
        </div>}
        {hud?.hint && !result && <div className="loop-hint">{t("loopTest.hint")}</div>}
        {result && <End result={result} round={round} codes={codes} onAgain={onAgain} onMenu={onMenu} onLeave={onLeave}/>}
    </div>
}

function End({result, round, codes, onAgain, onMenu, onLeave}: {result: RoundResult, round: number, codes: string[], onAgain: () => void, onMenu: () => void, onLeave: () => void}) {
    const order = result.shares.map((share, i) => ({share, i})).sort((a, b) => b.share - a.share)
    return <div className="loop-end">
        <div className="loop-end-card panel">
            <span className="loop-kicker loop-end-kicker">{t("loopTest.round", {round})}</span>
            <h2 className={result.won ? "loop-end-title loop-end-title--won" : "loop-end-title loop-end-title--lost"}>{t(result.won ? "loopTest.won" : "loopTest.lost")}</h2>
            <ol className="loop-end-list">
                {order.map(({share, i}) =>
                    <li key={i} className={i === 0 ? "loop-end-row loop-end-row--me" : "loop-end-row"}>
                        <span className="loop-end-flag"><CountryFlag code={codes[i]}/> <span>{translator().country(codes[i])}</span></span>
                        <span className="loop-end-bar"><span style={{width: `${Math.max(2, share / Math.max(order[0].share, 0.001) * 100)}%`, background: result.colours[i]}}/></span>
                        <span className="loop-end-share">{percentOf(share)}</span>
                    </li>)}
            </ol>
            <div className="loop-end-stats">{t("loopTest.stats", {cuts: result.kills, crashes: result.deaths})}</div>
            <button className="button button-action loop-play loop-end-again" type="button" onClick={onAgain}>{t("loopTest.again")}</button>
            <div className="loop-end-more">
                <button className="button button-secondary button-mini" type="button" onClick={onMenu}>{t("loopTest.maps")}</button>
                <button className="button button-secondary button-mini" type="button" onClick={onLeave}>{t("battleTest.back")}</button>
            </div>
        </div>
    </div>
}

type Slider = {key: keyof Knobs, label: string, min: number, max: number, step: number, show: (value: number) => string}

const SLIDERS: Slider[] = [
    {key: "speed", label: "Speed", min: 5, max: 14, step: 0.5, show: (v) => `${v} tiles/s`},
    {key: "rivals", label: "Rivals", min: 1, max: 5, step: 1, show: (v) => `${v}`},
    {key: "greed", label: "Rival greed", min: 0, max: 1, step: 0.05, show: (v) => `${Math.round(v * 100)}%`},
    {key: "hunter", label: "Rival hunting reach", min: 0, max: 1.5, step: 0.05, show: (v) => `${Math.round(v * 100)}%`},
    {key: "roundSeconds", label: "Round", min: 45, max: 240, step: 15, show: (v) => `${Math.floor(v / 60)}:${String(v % 60).padStart(2, "0")}`},
    {key: "tilt", label: "Camera tilt", min: 35, max: 65, step: 5, show: (v) => `${v}°`},
    {key: "zoom", label: "Zoom", min: 10, max: 40, step: 1, show: (v) => `${v} tiles across`},
    {key: "planeHeight", label: "Plane height", min: 0.3, max: 3, step: 0.1, show: (v) => `${v.toFixed(1)} plane lengths`},
    {key: "zoomCap", label: "Zoom out for the trail", min: 1, max: 4, step: 0.1, show: (v) => `up to ${v.toFixed(1)}×`},
    {key: "tilesPerPlayer", label: "Tiles per player", min: 600, max: 4000, step: 100, show: (v) => `${v.toLocaleString("en")}`},
]

function Tuning({knobs, ownFlag, onChange, onClose}: {knobs: Knobs, ownFlag: boolean, onChange: (next: Partial<Knobs>) => void, onClose: () => void}) {
    return <div className="loop-tuning-scrim" onPointerDown={(event) => event.target === event.currentTarget && onClose()}>
        <div className="loop-tuning panel">
            <div className="loop-tuning-head">
                <h2>Tuning</h2>
                <button className="icon-button" type="button" aria-label={t("common.close")} onClick={onClose}><CloseIcon/></button>
            </div>
            <Choices<Level> label="Rivals" picked={knobs.level} options={LEVELS.map((value) => ({value, label: value[0].toUpperCase() + value.slice(1)}))}
                            onPick={(level) => onChange({level})}/>
            <p className="loop-tuning-note">Next round</p>
            <Choices<CutCost> label="A cut costs" picked={knobs.cutCost} options={[{value: "land", label: "Land"}, {value: "trail", label: "Trail"}]}
                              onPick={(cutCost) => onChange({cutCost})}/>
            {SLIDERS.map((slider) =>
                <label key={slider.key} className="loop-tuning-row">
                    <span className="loop-tuning-label">{slider.label}<b>{slider.show(knobs[slider.key] as number)}</b></span>
                    <input type="range" min={slider.min} max={slider.max} step={slider.step} value={knobs[slider.key] as number}
                           onChange={(event) => onChange({[slider.key]: Number(event.target.value)})}/>
                </label>)}
            <label className="loop-tuning-row loop-tuning-check">
                <span className="loop-tuning-label">Flat camera</span>
                <input type="checkbox" checked={knobs.flatCamera} onChange={(event) => onChange({flatCamera: event.target.checked})}/>
            </label>
            <label className="loop-tuning-row loop-tuning-check">
                <span className="loop-tuning-label">Player colours</span>
                <input type="checkbox" checked={knobs.identity} onChange={(event) => onChange({identity: event.target.checked})}/>
            </label>
            {!ownFlag && <label className="loop-tuning-row">
                <span className="loop-tuning-label">Your flag</span>
                <select className="loop-tuning-select" value={knobs.flag} onChange={(event) => onChange({flag: event.target.value})}>
                    {FLAGS.map((code) => <option key={code} value={code}>{translator().country(code)}</option>)}
                </select>
            </label>}
            <button className="button button-secondary button-mini" type="button" onClick={() => onChange({...DEFAULT_KNOBS, province: knobs.province, flag: knobs.flag})}>Reset</button>
        </div>
    </div>
}

const FLAGS = ["fr", "de", "gb", "it", "es", "br", "jp", "pl", "us", "ca", "nl", "pt", "ro", "tr", "ma", "dz", "in", "mx", "ar", "ru", "ua"]

function SettingsIcon() {
    return <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M4 7h8"/>
        <path d="M18 7h2"/>
        <circle cx="15" cy="7" r="2.6"/>
        <path d="M4 17h2"/>
        <path d="M12 17h8"/>
        <circle cx="9" cy="17" r="2.6"/>
    </svg>
}

function SpeakerIcon({muted}: {muted: boolean}) {
    return <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M4 9h4l5-4v14l-5-4H4z" fill="currentColor"/>
        {muted ? <path d="M17 9l5 6M22 9l-5 6"/> : <path d="M17 8.5a5 5 0 0 1 0 7M19.5 6a8.5 8.5 0 0 1 0 12"/>}
    </svg>
}

function percentOf(share: number): string {
    return translator().number(share, {style: "percent", maximumFractionDigits: share < 0.1 ? 1 : 0})
}

function clockOf(seconds: number): string {
    const s = Math.ceil(seconds)
    return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`
}
