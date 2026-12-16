import type {ReactNode} from "react"
import Countdown from "@clickplanet/ui/Countdown.tsx"
import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import type {MatchClock} from "@clickplanet/ui/matchClock.ts"
import {t, translator} from "../../i18n/page.ts"
import {useSoundSettings} from "../sound/soundSettingsStore.ts"
import "./MatchHeader.css"

type Props = {
    clock?: MatchClock
    status?: ReactNode
    tools?: ReactNode
    onClose?: () => void
}

export default function MatchHeader({clock, status, tools, onClose}: Props) {
    return <div className="match-header">
        {status && <div className="match-status">{status}</div>}
        {clock && <Countdown {...clock} numbers={translator()}/>}
        <div className="match-tools">
            <MatchSoundButton/>
            {tools}
            {onClose && <button className="icon-button" type="button" onClick={onClose} aria-label={t("common.close")}><CloseIcon/></button>}
        </div>
    </div>
}

export function MatchLoading({tools, onClose}: Pick<Props, "tools" | "onClose">) {
    return <>
        <div className="match-top"><MatchHeader tools={tools} onClose={onClose}/></div>
        <div className="match-loading display" role="status">{t("common.loading")}</div>
    </>
}

function MatchSoundButton() {
    const enabled = useSoundSettings((s) => s.settings.enabled)
    const toggle = () => {
        const {settings, setSettings} = useSoundSettings.getState()
        setSettings({...settings, enabled: !settings.enabled})
    }
    return <button type="button" className="icon-button" onClick={toggle} aria-label={t(enabled ? "loopTest.soundOff" : "loopTest.soundOn")}>
        <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M4 9h4l5-4v14l-5-4H4z" fill="currentColor"/>
            {enabled ? <path d="M17 8.5a5 5 0 0 1 0 7M19.5 6a8.5 8.5 0 0 1 0 12"/> : <path d="M17 9l5 6M22 9l-5 6"/>}
        </svg>
    </button>
}
