import {type ReactNode, useState} from "react"
import type {Allegiance} from "../../domain/allegiance.ts"
import {minutesLeftOf} from "../../domain/allegiance.ts"
import type {VoidStatus} from "../../domain/worldVoid.ts"
import {t} from "../../i18n/page.ts"
import {useNow} from "../season/useNow.ts"
import mark from "../titles/art/small/void_reaper.svg"
import "./VoidChoice.css"

export function VoidMark() {
    return <img className="void-mark" alt="" src={mark}/>
}

type Props = {
    status: VoidStatus
    allegiance?: Allegiance
    disabled: boolean
    choose: (supporting: boolean) => Promise<void>
    children?: ReactNode
}

// The same decision lives next to the locator and in the flag picker. A
// second tap confirms the lock, so the locator can never pledge by accident.
export function VoidChoice({status, allegiance, disabled, choose, children}: Props) {
    const now = useNow()
    const [expanded, setExpanded] = useState(false)
    const [busy, setBusy] = useState(false)
    const [failed, setFailed] = useState(false)
    const side = allegiance?.occupation
    const supporting = !!side?.supporting
    const offer = status.support
    if (!offer || (!supporting && (disabled || status.paused || !status.hearts || allegiance?.closed))) return <>{children}</>
    const until = Math.max(supporting ? 0 : allegiance?.changeableAt ?? 0, supporting && status.paused ? 0 : side?.changeableAt ?? 0)
    const waiting = until > now
    const action = supporting ? t("worldVoid.leave") : t("worldVoid.join")
    const confirm = async () => {
        setBusy(true)
        setFailed(false)
        try {
            await choose(!supporting)
            setExpanded(false)
        } catch {
            setFailed(true)
        } finally {
            setBusy(false)
        }
    }

    return <div className="void-choice">
        <div className="void-choice-row">
            {children}
            <button type="button" className="void-choice-open button button-mini button-secondary"
                    aria-expanded={expanded} disabled={busy} onClick={() => setExpanded(!expanded)}>
                <VoidMark/>{action}
            </button>
        </div>
        {expanded && <div className="void-choice-detail panel-box">
            {!supporting && <p>{t("worldVoid.pledge", {cost: offer.cost})}</p>}
            <p>{t("worldVoid.term")}</p>
            {failed && <p className="country-picker-failed" role="alert">{t("picker.failed")}</p>}
            <div className="void-choice-row">
                <button className="button button-mini button-secondary" disabled={busy} type="button"
                        onClick={() => setExpanded(false)}>{t("common.cancel")}</button>
                <button className="button button-mini" type="button" onClick={confirm}
                        disabled={disabled || !!allegiance?.locked || busy || waiting}>
                    {waiting ? t("menu.minutesLeft", {minutes: minutesLeftOf(until, now)}) : t("common.confirm")}
                </button>
            </div>
        </div>}
    </div>
}

export function VoidDock({status, go}: {status?: VoidStatus, go: () => void}) {
    const line = status?.paused ? t("worldVoid.paused")
        : status?.support?.left && status.hearts ? t("worldVoid.edge") : t("worldVoid.wait")
    return <button type="button" className="void-dock panel-box" onClick={go}>
        <VoidMark/><span>{line}</span>
    </button>
}
