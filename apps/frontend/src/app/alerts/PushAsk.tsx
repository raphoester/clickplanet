import {useEffect, useRef, useState} from "react"
import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import {t} from "../../i18n/page.ts"
import "../news/BombNews.css"
import "./PushAsk.css"

export const PUSH_THANKS_MS = 3000

export type PushAskProps = {
    answer: (yes: boolean) => Promise<void>
    onDone: () => void
}

export default function PushAsk({answer, onDone}: PushAskProps) {
    const [thanked, setThanked] = useState(false)

    const done = useRef(onDone)
    useEffect(() => {
        done.current = onDone
    }, [onDone])

    useEffect(() => {
        if (!thanked) return
        const timer = setTimeout(() => done.current(), PUSH_THANKS_MS)
        return () => clearTimeout(timer)
    }, [thanked])

    const say = (yes: boolean) => {
        answer(yes).catch((e: unknown) => console.error("failed to keep the answer", e))
        if (yes) setThanked(true)
        else onDone()
    }

    return <div className="bomb-news push-ask" role="status" aria-live="polite">
        <div className="bomb-news-line push-ask-line panel">
            {thanked
                ? <span>{t("alerts.push.thanks")}</span>
                : <>
                    <span className="push-ask-question">{t("alerts.push.question")}</span>
                    <span className="push-ask-buttons">
                        <button type="button" className="button button-mini button-gold" onClick={() => say(true)}>
                            {t("alerts.push.yes")}
                        </button>
                        <button type="button" className="button button-mini button-secondary" onClick={() => say(false)}>
                            {t("alerts.push.no")}
                        </button>
                        <button type="button" className="push-ask-close" aria-label={t("common.close")} onClick={onDone}>
                            <CloseIcon size={16}/>
                        </button>
                    </span>
                </>}
        </div>
    </div>
}
