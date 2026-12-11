import {useCallback} from 'react'
import {marked} from '../../domain/guides.ts'
import {useGuides} from '../guides/guidesStore.ts'

// Seen, or not known yet: the tip shows only once the account's marks say it never did.
export function useFortifyGuide() {
    const seen = useGuides((guides) => !guides.known || marked(guides.marks, "fortify", "seen"))
    const mark = useGuides((guides) => guides.mark)
    const markSeen = useCallback(() => mark("fortify", "seen"), [mark])
    return {seen, markSeen}
}
