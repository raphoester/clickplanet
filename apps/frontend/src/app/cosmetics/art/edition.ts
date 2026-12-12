// The same season keeps its enamel after the sale ends. Its localized date belongs beside the pin.
export function edition(season: string) {
    if (season === "demo") return "dusk"
    const number = /^(?:season[._-]?|s)?(\d+)$/.exec(season)?.[1]
    if (!number) return undefined
    return ["dawn", "dusk", "polar"][Number(number) % 3]
}
