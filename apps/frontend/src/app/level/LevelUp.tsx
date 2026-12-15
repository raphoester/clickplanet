import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {PlayerLevel} from "../../backends/progression.ts"
import {nextUnlock, unlockedBy} from "../../domain/level.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import {t, translator} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import BonusName from "./BonusName.tsx"
import Moment from "../moment/Moment.tsx"
import MomentMedal from "../moment/MomentMedal.tsx"
import {useLevel} from "./levelStore.ts"
import "./Level.css"

// The sparks: the level's pearl, with gold and cream.
const SPARKS = ["var(--xp)", "var(--xp-light)", "var(--gold)", "var(--cream)"]

export type LevelUpProps = {
    level: PlayerLevel
    // The level shown before: none for the account's first, which names no kind unlocked.
    from?: number
    play: PlaySound
    onClose: () => void
}

// The moment's frame, with the level's number on a pearl piece where the medal lands, the kinds of bonus the raise unlocked and the
// next one. Nothing closes it before it has landed.
export default function LevelUp({level, from, play, onClose}: LevelUpProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const nameId = useId()
    const [ready, setReady] = useState(false)
    const unlocks = useLevel((store) => store.unlocks)
    const unlocked = from === undefined ? [] : unlockedBy(unlocks, from, level.level)
    const next = nextUnlock(unlocks, level.level)

    useEffect(() => {
        play("title")
        const timer = setTimeout(() => setReady(true), TITLE_REVEAL.ready * 1000)
        return () => clearTimeout(timer)
    }, [play])

    useModalDialog(dialog, () => {
        if (ready) onClose()
    })

    const timing = {"--impact": `${TITLE_REVEAL.impact * 1000}ms`} as CSSProperties

    return <Moment dialog={dialog}
                   headId={headId}
                   head={t("level.up")}
                   labelledBy={`${headId} ${nameId}`}
                   className="level-up"
                   style={timing}
                   actions={ready && <button type="button" className="button button-action" onClick={onClose}>{t("common.ok")}</button>}
                   over={<div className="moment-flash" aria-hidden="true"/>}>
        <MomentMedal sparks={SPARKS}>
            <span className="level-up-badge" aria-hidden="true">{translator().number(level.level)}</span>
        </MomentMedal>
        <p id={nameId} className="moment-name level-up-name">{t("level.level", {level: level.level})}</p>
        {unlocked.map(({kind}) => <p key={kind} className="moment-line level-up-unlocked">
            {rich("level.unlockedNow", {bonus: <BonusName kind={kind}/>})}
        </p>)}
        {next && <p className="moment-line level-up-next">
            {rich("level.nextUnlock", {bonus: <BonusName kind={next.kind}/>, level: next.level})}
        </p>}
    </Moment>
}
