// What a click does to a tile, as the page can tell before the server answers: nothing on a tile of the clicker's own
// flag, a hit on a tile with shields, else a take.
export type ClickOutcome = "taken" | "shielded" | "unchanged"

export function outcomeOf(owner: string | undefined, flag: string, shields: number): ClickOutcome {
    if (owner === flag) return "unchanged"
    return shields > 0 ? "shielded" : "taken"
}
