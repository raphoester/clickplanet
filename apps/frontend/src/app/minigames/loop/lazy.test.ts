import {readdirSync, readFileSync} from "node:fs"
import {fileURLToPath} from "node:url"
import {describe, expect, it} from "vitest"

const SRC = fileURLToPath(new URL("../../../", import.meta.url))
const GAMES = ["app/minigames/loop/", "app/minigames/flag/"]

function importsOfGames(source: string): string[] {
    return [...source.matchAll(/^\s*import\s+(?!type\b)(?:(?!\bimport\b)[^;])*?from\s+["']([^"']*\/(?:loop|flag)\/[^"']*)["']/gm)].map((found) => found[1])
}

describe("the loop and flag battles", () => {
    const outside = readdirSync(SRC, {recursive: true, encoding: "utf8"})
        .filter((file) => /\.tsx?$/.test(file) && !GAMES.some((path) => file.startsWith(path)) && !file.startsWith("gen/"))

    it("load their shared terrain only inside a lazy game", () => {
        const found = outside.flatMap((file) => importsOfGames(readFileSync(SRC + file, "utf8")).map((path) => `${file}: ${path}`))

        expect(found).toEqual([])
    })

    it("keep the solo entries behind clash access and the tester switches", () => {
        const loaders = outside.filter((file) => readFileSync(SRC + file, "utf8").includes(`import("../minigames/loop/`))
        const screen = readFileSync(`${SRC}app/play/PlayScreen.tsx`, "utf8")
        const main = readFileSync(`${SRC}main.tsx`, "utf8")

        expect(loaders).toEqual(["app/play/PlayScreen.tsx"])
        expect(screen).toContain("{ready && canClash && backends.flagTest && !clashSeated && !watched && <Suspense")
        expect(main.match(/flagTest: page\.searchParams\.get\("flagTest"\) === "1"/g)).toHaveLength(2)
        expect(screen).toContain("{ready && canClash && backends.loopTest && <Suspense")
        expect(main.match(/loopTest: page\.searchParams\.get\("loopTest"\) === "1"/g)).toHaveLength(2)
    })
})
