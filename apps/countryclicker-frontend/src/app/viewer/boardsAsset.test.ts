import {readFileSync} from "node:fs"
import {fileURLToPath} from "node:url"
import {describe, expect, it} from "vitest"
import countries from "../../../static/countries/countries.json"
import {BOARDS} from "./boardsAsset.ts"

const STATIC = fileURLToPath(new URL("../../../static/", import.meta.url))

describe("BOARDS", () => {
    // ClickPlanet's map:audit: a seat gives ground to each country a board's lattice misses.
    it.each(Object.keys(BOARDS))("gives every flag a capital on %s", (name) => {
        const file = readFileSync(`${STATIC}boards/${name}/${BOARDS[name].files.capitals}`, "utf8")
        const {capitals} = JSON.parse(file) as {capitals: Record<string, number>}
        expect(Object.keys(countries).filter((flag) => capitals[flag] === undefined)).toEqual([])
    })
})
