import {useCallback, useEffect, useRef, useState} from "react"
import {Debrief} from "../../backends/turn.ts"
import {Battle, battleKeyOf} from "../../domain/battle.ts"
import {briefAwaited} from "../../domain/battleBrief.ts"

export type BattleOverState = {
    over?: Battle
    awaiting: boolean
    dismiss: () => void
}

// A battle is over when its turn ends, or at once when its arena finished: the line shows once for it.
export function useBattleOver(battle: Battle | undefined, debrief: Debrief | undefined, finished?: string): BattleOverState {
    const [over, setOver] = useState<Battle>()
    const previous = useRef(battle)
    const shown = useRef<string | undefined>(undefined)

    useEffect(() => {
        const was = previous.current
        previous.current = battle
        const ended = battle && battle.roundId !== "" && battle.roundId === finished ? battle : !battle ? was : undefined
        if (!ended || shown.current === battleKeyOf(ended)) return
        shown.current = battleKeyOf(ended)
        setOver(ended)
    }, [battle, finished])

    const dismiss = useCallback(() => setOver(undefined), [])

    return {over, awaiting: over !== undefined && briefAwaited(over, debrief), dismiss}
}
