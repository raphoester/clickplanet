import {useEffect, useRef, useState} from "react"
import {createPortal} from "react-dom"
import {t} from "../../../i18n/page.ts"
import LoopScreen from "./LoopScreen.tsx"
import "./loop.css"

export type LoopLayerProps = {
    country: string
    sleep: (asleep: boolean) => void
}

type Stage = "idle" | "open" | "leaving"

const FADE_MS = 400

export default function LoopLayer({country, sleep}: LoopLayerProps) {
    const [stage, setStage] = useState<Stage>("idle")
    const [shown, setShown] = useState(false)
    const globe = useRef(sleep)
    globe.current = sleep

    useEffect(() => () => hideGame(false), [])

    useEffect(() => {
        if (stage !== "open") return
        const landed = window.setTimeout(() => globe.current(true), FADE_MS)
        return () => window.clearTimeout(landed)
    }, [stage])

    const open = () => {
        hideGame(true)
        setStage("open")
        requestAnimationFrame(() => setShown(true))
    }

    const leave = () => {
        if (stage !== "open") return
        setStage("leaving")
        setShown(false)
        globe.current(false)
        window.setTimeout(() => {
            hideGame(false)
            setStage("idle")
        }, FADE_MS)
    }

    return <>
        {stage === "idle" && <div className="loop-entry">
            <button className="button button-secondary loop-entry-button" type="button" onClick={open}>{t("loopTest.button")}</button>
        </div>}
        {stage !== "idle" && createPortal(<div className={shown ? "loop-match shown" : "loop-match"}>
            <LoopScreen flag={flagOf(country)} onLeave={leave}/>
        </div>, document.body)}
    </>
}

function flagOf(country: string): string | undefined {
    return /^[a-z]{2}$/.test(country) ? country : undefined
}

function hideGame(hidden: boolean) {
    const root = document.getElementById("root")
    if (!root) return
    root.inert = hidden
    root.classList.toggle("loop-asleep", hidden)
}
