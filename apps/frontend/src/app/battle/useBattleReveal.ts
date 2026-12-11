import {useCallback, useEffect, useMemo, useState} from "react"
import {ClosedRound} from "../../backends/standings.ts"
import {Battle, battleDue, battleKeyOf} from "../../domain/battle.ts"
import {DAY_BRIEF_WAIT_MS, dayBriefAwaited} from "../../domain/battleBrief.ts"
import {keysOf} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"

export type BattleRevealState = {
    battle?: Battle
    dismiss: () => void
}

// Once per account: none before the account's marks are known.
export function useBattleReveal(battle: Battle | undefined, closed: ClosedRound | undefined): BattleRevealState {
    const known = useGuides((guides) => guides.known)
    const marks = useGuides((guides) => guides.marks)
    const mark = useGuides((guides) => guides.mark)
    const seen = useMemo(() => keysOf(marks, "battle"), [marks])
    const [waited, setWaited] = useState<string>()
    const key = battle && battleKeyOf(battle)

    useEffect(() => {
        if (!key) return
        const timer = setTimeout(() => setWaited(key), DAY_BRIEF_WAIT_MS)
        return () => clearTimeout(timer)
    }, [key])

    const dismiss = useCallback(() => {
        if (key) mark("battle", key)
    }, [key, mark])

    const held = battle !== undefined && waited !== key && dayBriefAwaited(battle, closed)
    return {battle: known && battleDue(battle, seen) && !held ? battle : undefined, dismiss}
}
