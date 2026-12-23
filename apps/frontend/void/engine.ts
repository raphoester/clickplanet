export type Tile = {ID: number; X: number; Y: number; Flag: string; Color: string; Links: number[] | null}
export type Area = {Board: string; Centre: number; Epicentre: number; Tiles: Tile[]}
export type Cell = {
    ID: number
    Born: number
    HP: number
    Capacity: number
    Contracting: boolean
    Core: number
    Source: number
    Open: boolean
    Dying: number
    Gestation: number
}
export type Heart = {ID: number; Energy: number; Max: number; Mature: boolean; Level?: number}
export type Regulation = {
    Origin: number
    Spore: number
    SporeIn: number
    Counter: number
    Strength: number
    Effective: number
    Automatic: boolean
    Paused: boolean
    Contain: boolean
    Remaining: number
    Opening: number
    Reference: number
    Change: number
    GrowthLeft: number
    Response: "" | "defend" | "brake"
    Hold: number
    Cooldown: number
    Defences: number
    Brakes: number
}
export type Stats = {Clicks: number; Strikes: number; Saved: number; Kills: number}
export type Filament = {From: number; To: number; Remaining: number}
export type Frame = {
    Regulation: Regulation
    Ticks: number
    Tokens: number
    Power: number
    Started: number
    Players: Stats
    You: Stats
    Occupied: Record<string, number>
    Cells: Cell[]
    Hearts: Heart[]
    Hits: {Tile: number; Freed: boolean; Killed: boolean; You: boolean}[] | null
    Transfers: {Path: number[]; Energy: number}[] | null
    Filaments: Filament[] | null
}
export type Scene = Pick<Frame, "Cells" | "Hearts" | "Hits" | "Transfers" | "Filaments"> & {
    Regulation: Pick<Regulation, "Origin" | "Remaining" | "Spore" | "SporeIn">
}

declare const Go: new () => {importObject: WebAssembly.Imports; run(instance: WebAssembly.Instance): Promise<void>}
declare const voidCommand: (...args: (number | string)[]) => string | boolean

const unpack = async (id: string) => {
    const binary = atob(document.getElementById(id)!.textContent!)
    const bytes = Uint8Array.from(binary, c => c.charCodeAt(0))
    const result = new Blob([bytes]).stream().pipeThrough(new DecompressionStream("gzip"))
    return new Response(result).arrayBuffer()
}

export const boot = async () => {
    const go = new Go()
    const [engine, terrain] = await Promise.all([unpack("engine"), mapAssets()])
    const {instance} = await WebAssembly.instantiate(engine, go.importObject)
    void go.run(instance)
    const ready = voidCommand("load", terrain.board)
    if (ready !== true) throw new Error(String(ready))
    return terrain
}

export async function mapAssets() {
    const board = new TextDecoder().decode(await unpack("area"))
    const area = JSON.parse(board) as Area
    const flags = new Map<string, HTMLImageElement>()
    const urls: Record<string, string> = JSON.parse(document.getElementById("flags")!.textContent!)
    await Promise.all(
        Object.entries(urls).map(async ([code, url]) => {
            const image = new Image()
            image.src = url
            await image.decode()
            flags.set(code, image)
        })
    )
    return {area, flags, board}
}

export function command(op: "strike", id: number): Frame | undefined
export function command(op: "start" | "configure" | "step" | "tune" | "stop", ...args: (number | string)[]): Frame
export function command(op: string, ...args: (number | string)[]): Frame | undefined {
    const result = voidCommand(op, ...args)
    if (result === false && op === "strike") return undefined
    if (typeof result !== "string" || !result.startsWith("{")) throw new Error(String(result))
    return JSON.parse(result) as Frame
}
