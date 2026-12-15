import {readdirSync, readFileSync} from "node:fs"
import {fileURLToPath} from "node:url"
import {describe, expect, it} from "vitest"

const SRC = fileURLToPath(new URL("../../../", import.meta.url))
const LOOP = "app/minigames/loop/"

function importsOfLoop(source: string): string[] {
    return [...source.matchAll(/^\s*import\s+(?!type\b)(?:(?!\bimport\b)[^;])*?from\s+["']([^"']*\/loop\/[^"']*)["']/gm)].map((found) => found[1])
}

describe("the loop battle", () => {
    const outside = readdirSync(SRC, {recursive: true, encoding: "utf8"})
        .filter((file) => /\.tsx?$/.test(file) && !file.startsWith(LOOP) && !file.startsWith("gen/"))

    it("is never imported but lazily, so a page without ?loopTest=1 loads none of it", () => {
        const found = outside.flatMap((file) => importsOfLoop(readFileSync(SRC + file, "utf8")).map((path) => `${file}: ${path}`))

        expect(found).toEqual([])
    })

    it("is loaded only by the play screen, behind the tester's flag", () => {
        const loaders = outside.filter((file) => readFileSync(SRC + file, "utf8").includes(`import("../minigames/loop/`))
        const screen = readFileSync(`${SRC}app/play/PlayScreen.tsx`, "utf8")
        const main = readFileSync(`${SRC}main.tsx`, "utf8")

        expect(loaders).toEqual(["app/play/PlayScreen.tsx"])
        expect(screen).toContain("{ready && backends.loopTest && <Suspense")
        expect(main.match(/loopTest: page\.searchParams\.get\("loopTest"\) === "1"/g)).toHaveLength(2)
    })
})
