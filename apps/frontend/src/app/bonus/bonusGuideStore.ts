import {create} from 'zustand'
import {ChargeKind} from '../../domain/bonus.ts'
import {bonusGuideOf, BonusGuide, isFirstWin, LEARNED_GUIDE, usedKeyOf, usesOf, LEARNING_USES} from '../../domain/bonusGuide.ts'
import {useGuides} from '../guides/guidesStore.ts'

type BonusGuideStore = {
    guide: BonusGuide
    markUsed: (kind: ChargeKind) => void
    markWon: (kind: ChargeKind) => void
}

const guideOf = ({known, marks}: ReturnType<typeof useGuides.getState>) => known ? bonusGuideOf(marks) : LEARNED_GUIDE

export const useBonusGuide = create<BonusGuideStore>()((_, get) => ({
    guide: guideOf(useGuides.getState()),
    markUsed: (kind) => {
        const uses = usesOf(get().guide, kind)
        if (uses < LEARNING_USES) useGuides.getState().mark("bonusUsed", usedKeyOf(kind, uses + 1))
    },
    markWon: (kind) => {
        if (isFirstWin(get().guide, kind)) useGuides.getState().mark("bonusWon", kind)
    },
}))

useGuides.subscribe((guides, before) => {
    if (guides.known !== before.known || guides.marks !== before.marks) useBonusGuide.setState({guide: guideOf(guides)})
})
