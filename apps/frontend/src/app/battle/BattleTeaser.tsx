import {CSSProperties, useEffect, useId, useRef, useState} from "react"
import {TeaserCard} from "../../backends/promo.ts"
import {BattleToCome} from "../../backends/turn.ts"
import {TITLE_REVEAL} from "../../domain/titleReveal.ts"
import {t} from "../../i18n/page.ts"
import {useModalDialog} from "@clickplanet/ui/useDialog.ts"
import Moment from "../moment/Moment.tsx"
import {useNow} from "../season/useNow.ts"
import {PlaySound} from "../sound/soundPlayer.ts"
import {battleName, battleWhenLine, teaserClockLine} from "./battleLines.ts"
import {useSteadyWidth} from "./steadyWidth.ts"
import TeaserCarousel from "./TeaserCarousel.tsx"
import "./Battle.css"

export type BattleTeaserProps = {
    battle: BattleToCome
    cards: readonly TeaserCard[]
    // The player opened it: no sound, no slam, and it closes at once.
    asked?: boolean
    play: PlaySound
    onClose: () => void
}

// A battle to come, full screen: when, what it is worth, the operator's words, and its rule set's cards. Asked for, it
// is also the battle that plays, counted down to its end.
export default function BattleTeaser({battle, cards, asked = false, play, onClose}: BattleTeaserProps) {
    const dialog = useRef<HTMLDivElement>(null)
    const headId = useId()
    const [ready, setReady] = useState(asked)
    const now = useNow()
    const left = useRef<HTMLParagraphElement>(null)
    const clockLine = teaserClockLine(battle, now)
    useSteadyWidth(left, clockLine)

    useEffect(() => {
        if (asked) return
        play("title")
        const timer = setTimeout(() => setReady(true), TITLE_REVEAL.ready * 1000)
        return () => clearTimeout(timer)
    }, [asked, play])

    useModalDialog(dialog, () => {
        if (ready) onClose()
    })

    const timing = {"--impact": `${TITLE_REVEAL.impact * 1000}ms`} as CSSProperties

    return <Moment dialog={dialog}
                   headId={headId}
                   head={battleName(battle)}
                   labelledBy={headId}
                   mood="battle"
                   className={asked ? "battle-reveal battle-teaser battle-teaser--asked" : "battle-reveal battle-teaser"}
                   style={timing}
                   actions={ready && <button type="button" className="button button-action" onClick={onClose}>{t("battle.toTheGlobe")}</button>}
                   over={!asked && <div className="moment-flash" aria-hidden="true"/>}>
        <p ref={left} className="battle-brief-times battle-teaser-left" role="timer">
            <span>{clockLine}</span>
        </p>
        <p className="moment-line battle-teaser-when">{battleWhenLine(battle, now)}</p>
        {battle.description !== "" && <p className="battle-brief-text battle-teaser-words" dir="auto">{battle.description}</p>}
        <TeaserCarousel cards={cards}/>
    </Moment>
}
