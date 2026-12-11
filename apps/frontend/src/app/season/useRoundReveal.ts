import {useCallback, useMemo, useState} from "react"
import {ClosedRound} from "../../backends/standings.ts"
import {Battle} from "../../domain/battle.ts"
import {keysOf} from "../../domain/guides.ts"
import {Reveal, revealKeyOf, revealsDue} from "../../domain/roundReveal.ts"
import {useGuides} from "../guides/guidesStore.ts"

export type RoundRevealState = {
    due: readonly Reveal[]
    dismiss: (reveal: Reveal) => void
}

const NONE: readonly Reveal[] = []

// Once per account: none before the account's marks are known.
export function useRoundReveal(closed: ClosedRound | undefined, battle: Battle | undefined): RoundRevealState {
    const [openedAt] = useState(Date.now)
    const known = useGuides((guides) => guides.known)
    const marks = useGuides((guides) => guides.marks)
    const mark = useGuides((guides) => guides.mark)

    const dismiss = useCallback((reveal: Reveal) => mark("round", revealKeyOf(reveal)), [mark])

    const due = useMemo(
        () => known ? revealsDue(closed, openedAt, keysOf(marks, "round"), battle) : NONE,
        [known, closed, openedAt, marks, battle],
    )
    return {due, dismiss}
}
