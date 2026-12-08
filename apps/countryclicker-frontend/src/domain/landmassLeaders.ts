// The flag that leads a landmass, and how many of its tiles it holds.
export type Leader = {holder: string, held: number}

// Each landmass's leader, as ClickPlanet's holdings rank them: the flag that holds the most of its tiles, the first code
// on a tie. The globe paints that flag over the landmass zoomed out.
export class LandmassLeaders {
    private readonly leaders: (Leader | undefined)[]

    // `assignment` is each tile's landmass, in tile order (the borders file's); landmass 0 is none.
    constructor(private readonly assignment: Uint16Array, private readonly landmasses: number) {
        this.leaders = new Array(landmasses)
    }

    // Counts the tiles again, `owners` one byte a tile (0 neutral, else the nation's index plus one) and `flags` each
    // nation's flag by index: the landmasses whose leader moved.
    count(owners: Uint8Array, flags: readonly string[]): number[] {
        const nations = flags.length + 1
        const held = new Uint32Array(this.landmasses * nations)
        const tiles = Math.min(owners.length, this.assignment.length)
        for (let i = 0; i < tiles; i++) {
            const owner = owners[i]
            if (owner === 0 || owner >= nations) continue
            held[this.assignment[i] * nations + owner]++
        }
        const moved: number[] = []
        for (let landmass = 1; landmass < this.landmasses; landmass++) {
            let leader: Leader | undefined
            for (let owner = 1; owner < nations; owner++) {
                const count = held[landmass * nations + owner]
                const holder = flags[owner - 1]
                if (count === 0) continue
                if (!leader || count > leader.held || (count === leader.held && holder < leader.holder)) leader = {holder, held: count}
            }
            const was = this.leaders[landmass]
            if (was?.holder === leader?.holder && was?.held === leader?.held) continue
            this.leaders[landmass] = leader
            moved.push(landmass)
        }
        return moved
    }

    leaderOf(landmass: number): Leader | undefined {
        return this.leaders[landmass]
    }
}
