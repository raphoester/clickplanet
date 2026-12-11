import {useCallback, useEffect, useMemo, useState} from "react"
import {TeaserCard} from "../../backends/promo.ts"
import {BattleToCome} from "../../backends/turn.ts"
import {battleTeaserDue, Teased, TEASER_AFTER_CLICKS, teaserKeyOf} from "../../domain/battleTeaser.ts"
import {newestOf} from "../../domain/guides.ts"
import {ListenForClicks} from "../clicks/acceptedClicks.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {useBattleCards} from "./teaserCardsStore.ts"

export type Teaser = {battle: BattleToCome, cards: readonly TeaserCard[]}

export type BattleTeaserState = {
    teaser?: Teaser
    teased: Teased | null
    dismiss: (battle: BattleToCome) => void
}

// The next battle's teaser, when the time rules say so and promo has cards for it (`useTeaserCards`). `guided` is a
// first visit, which plays its clicks before a full screen talks of a battle. A battle with no cards is asked again on
// the next page. Nothing before the account's marks are known: another browser may have told it.
export function useBattleTeaser(
    battle: BattleToCome | undefined,
    now: number,
    guided: boolean,
    listenForClicks: ListenForClicks,
): BattleTeaserState {
    const known = useGuides((guides) => guides.known)
    const marks = useGuides((guides) => guides.marks)
    const mark = useGuides((guides) => guides.mark)
    const teased: Teased | null = useMemo(() => newestOf(marks, "battleTeaser") ?? null, [marks])
    const [clicks, setClicks] = useState(0)
    const ready = known && (!guided || clicks >= TEASER_AFTER_CLICKS)

    const counting = guided && clicks < TEASER_AFTER_CLICKS
    useEffect(() => {
        if (!counting) return
        return listenForClicks(() => setClicks((count) => count + 1))
    }, [listenForClicks, counting])

    const due = battleTeaserDue(battle, teased, now, ready)
    const cards = useBattleCards(due ? teaserKeyOf(battle) : undefined)

    // Told is told, whether the teaser came on its own or the player asked for it. A battle that started is never
    // teased again, and its mark would only hide the next one's: it is not kept.
    const dismiss = useCallback((shown: BattleToCome) => {
        if (shown.startsAt <= Date.now()) return
        mark("battleTeaser", teaserKeyOf(shown))
    }, [mark])

    return {teaser: due && cards !== undefined && cards.length > 0 ? {battle, cards} : undefined, teased, dismiss}
}
