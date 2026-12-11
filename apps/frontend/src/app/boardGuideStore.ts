import {create} from "zustand"
import {marked} from "../domain/guides.ts"
import {useGuides} from "./guides/guidesStore.ts"

type BoardGuideStore = {
    // Told already, or not known yet: the hint shows only once the account's marks say it never did.
    guided: boolean
    markGuided: () => void
}

const guidedOf = ({known, marks}: ReturnType<typeof useGuides.getState>) => !known || marked(marks, "leaderboard", "points")

export const useBoardGuide = create<BoardGuideStore>()(() => ({
    guided: guidedOf(useGuides.getState()),
    markGuided: () => useGuides.getState().mark("leaderboard", "points"),
}))

useGuides.subscribe((guides) => useBoardGuide.setState({guided: guidedOf(guides)}))
