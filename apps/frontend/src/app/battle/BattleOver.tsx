import {useEffect, useRef, useState} from "react"
import {BATTLE_OVER_MS} from "../../domain/battle.ts"
import {t} from "../../i18n/page.ts"
import SwordsArt from "../components/SwordsArt.tsx"
import "./Battle.css"
import "./War.css"

export type BattleOverProps = {
    awaiting: boolean
    onDone: () => void
}

export default function BattleOver({awaiting, onDone}: BattleOverProps) {
    const done = useRef(onDone)
    useEffect(() => {
        done.current = onDone
    }, [onDone])

    // A line that waited for the brief goes as the brief comes.
    const [waited] = useState(awaiting)
    useEffect(() => {
        if (awaiting) return
        const timer = setTimeout(() => done.current(), waited ? 0 : BATTLE_OVER_MS)
        return () => clearTimeout(timer)
    }, [awaiting, waited])

    const className = ["battle-over", awaiting && "battle-over--awaiting"].filter(Boolean).join(" ")
    return <div className={className} role="status" aria-live="polite">
        <div className="battle-over-line panel war-tape">
            <span className="war-disc" aria-hidden="true"><SwordsArt/></span>
            <span className="battle-over-text">
                <strong className="display">{t("battle.overNotice")}</strong>
                {awaiting && <span className="battle-over-coming">{t("battle.resultsComing")}</span>}
            </span>
        </div>
    </div>
}
