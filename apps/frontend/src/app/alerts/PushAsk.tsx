import {useEffect, useRef, useState} from "react"
import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import {t} from "../../i18n/page.ts"
import type {TurnedOn} from "./webPush.ts"
import "../news/BombNews.css"
import "./PushAsk.css"

export const PUSH_RESULT_MS = 3000

export type PushAskProps = {
    answer: (yes: boolean) => Promise<void>
    // After a yes: the browser's prompt, then the subscription. answered: the yes being kept.
    turnOn: (answered: Promise<void>) => Promise<TurnedOn>
    onDone: () => void
}

type Phase = "asking" | "prompting" | "on" | "blocked"

export default function PushAsk({answer, turnOn, onDone}: PushAskProps) {
    const [phase, setPhase] = useState<Phase>("asking")

    const done = useRef(onDone)
    useEffect(() => {
        done.current = onDone
    }, [onDone])

    useEffect(() => {
        if (phase !== "on" && phase !== "blocked") return
        const timer = setTimeout(() => done.current(), PUSH_RESULT_MS)
        return () => clearTimeout(timer)
    }, [phase])

    const no = () => {
        answer(false).catch((e: unknown) => console.error("failed to keep the answer", e))
        onDone()
    }

    const yes = () => {
        const answered = answer(true)
        answered.catch((e: unknown) => console.error("failed to keep the answer", e))
        setPhase("prompting")
        turnOn(answered).then(
            (turned) => turned === "dismissed" ? done.current() : setPhase(turned),
            (e: unknown) => {
                console.error("failed to turn the attack alerts on", e)
                done.current()
            },
        )
    }

    return <div className="bomb-news push-ask" role="status" aria-live="polite">
        <div className="bomb-news-line push-ask-line panel">
            {phase === "on" && <span>{t("alerts.push.on")}</span>}
            {phase === "blocked" && <span>{t("alerts.push.blocked")}</span>}
            {(phase === "asking" || phase === "prompting") && <>
                <span className="push-ask-question">{t("alerts.push.question")}</span>
                <span className="push-ask-buttons">
                    <button type="button" className="button button-mini button-action" disabled={phase === "prompting"}
                            onClick={yes}>
                        {t("alerts.push.yes")}
                    </button>
                    <button type="button" className="button button-mini button-secondary" disabled={phase === "prompting"}
                            onClick={no}>
                        {t("alerts.push.no")}
                    </button>
                    <button type="button" className="icon-button push-ask-close" aria-label={t("common.close")} onClick={onDone}>
                        <CloseIcon size={16}/>
                    </button>
                </span>
            </>}
        </div>
    </div>
}
