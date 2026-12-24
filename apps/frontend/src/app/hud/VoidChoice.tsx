import {type ReactNode, useState} from "react"
import {LockIcon, SwapIcon} from "@clickplanet/ui/icons.tsx"
import type {Allegiance} from "../../domain/allegiance.ts"
import {minutesLeftOf} from "../../domain/allegiance.ts"
import type {VoidStatus} from "../../domain/worldVoid.ts"
import {t} from "../../i18n/page.ts"
import {useNow} from "../season/useNow.ts"
import {describeEnd} from "../endTime.ts"
import Modal from "../components/Modal.tsx"
import mark from "../components/void-flag.svg"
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

// The locator and the pledge are separate tap targets. The full action belongs
// in the confirmation and the picker, where there isn't a flag beside it.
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
    const compact = supporting || !!children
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

    const open = () => {
        setFailed(false)
        setExpanded(true)
    }
    const close = () => setExpanded(false)
    const locked = waiting || !!allegiance?.locked
    const trigger = <button type="button" className="void-choice-open button button-mini button-secondary"
                            title={action} aria-haspopup="dialog" disabled={busy} onClick={open}>
        {locked ? <LockIcon/> : supporting ? <SwapIcon/> : !compact && <VoidMark/>}
        <span>{compact ? t(supporting ? "common.leave" : "common.join") : action}</span>
    </button>
    const actions = expanded && <div className="void-choice-actions">
        <button className="button button-secondary" disabled={busy} type="button" onClick={close}>
            {t("common.cancel")}
        </button>
        <button className="button button-action" type="button" onClick={confirm} disabled={disabled || locked || busy}>
            {waiting ? t("menu.minutesLeft", {minutes: minutesLeftOf(until, now)})
                : allegiance?.locked ? t("menu.locked") : t("common.confirm")}
        </button>
    </div>
    return <>
        {children ? <div className="void-choice-row">{children}{trigger}</div> : trigger}
        {expanded && <Modal title={action} className="void-choice-modal" onClose={busy ? undefined : close} footer={actions}>
            {!supporting && <p>{t("worldVoid.pledge", {cost: offer.cost})}</p>}
            <p>{allegiance?.locked ? t("picker.lockedNow")
                : waiting ? t("worldVoid.unlockAt", {time: describeEnd(until, now)})
                    : t(supporting ? "worldVoid.returnWait" : "worldVoid.term")}</p>
            {failed && <p className="country-picker-failed" role="alert">{t("picker.failed")}</p>}
        </Modal>}
    </>
}

export function VoidDock({status, go}: {status?: VoidStatus, go: () => void}) {
    const line = status?.paused ? t("worldVoid.paused")
        : !status?.hearts || status.remainingBeats || !status.support ? t("worldVoid.wait")
            : status.support.left ? t("worldVoid.edge") : t("worldVoid.limit")
    return <button type="button" className="void-dock panel-box" onClick={go}>
        <VoidMark/><span>{line}</span>
    </button>
}
