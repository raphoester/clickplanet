import {Decided, Told, toldMarksOf, toldOf} from "../../domain/flagSubmissions.ts"
import {useGuides} from "../guides/guidesStore.ts"

// None before the account's marks are known: a decision another browser told is not told again.
export function toldSubmissions(): Told | undefined {
    const {known, marks} = useGuides.getState()
    return known ? toldOf(marks) : undefined
}

export function keepTold(fresh: readonly Decided[]): void {
    const {mark} = useGuides.getState()
    for (const key of toldMarksOf(fresh)) mark("flagSubmission", key)
}
