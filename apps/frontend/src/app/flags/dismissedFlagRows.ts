import {create} from "zustand"
import {keysOf} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"

// The rows of the account's flags the player put away, by key, kept on the account. None before its marks are known.
type DismissedFlagRowsStore = {
    dismissed: ReadonlySet<string>
    dismiss: (key: string) => void
}

const dismissedOf = ({marks}: ReturnType<typeof useGuides.getState>) => keysOf(marks, "flagRow")

export const useDismissedFlagRows = create<DismissedFlagRowsStore>()(() => ({
    dismissed: dismissedOf(useGuides.getState()),
    dismiss: (key) => useGuides.getState().mark("flagRow", key),
}))

useGuides.subscribe((guides, before) => {
    if (guides.marks !== before.marks) useDismissedFlagRows.setState({dismissed: dismissedOf(guides)})
})
