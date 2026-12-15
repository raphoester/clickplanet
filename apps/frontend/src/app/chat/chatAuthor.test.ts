import {describe, expect, it} from "vitest"
import {NameColor} from "../../backends/player.ts"
import {authorOf} from "./chatAuthor.ts"

describe("authorOf", () => {
    const ana = {name: "Ana", color: NameColor.TEAL, admin: false, guest: false}

    it("gives the same author for the same nameplate, so a chat line is not drawn again", () => {
        expect(authorOf(ana)).toBe(authorOf(ana))
    })

    it("gives a new author for a new nameplate, as a rename or a new color", () => {
        const renamed = {...ana, name: "Anna"}

        expect(authorOf(renamed)).not.toBe(authorOf(ana))
        expect(authorOf(renamed).name).toBe("Anna")
    })

    it("gives one author for an account nobody can name, and one for an account not read yet", () => {
        expect(authorOf(null)).toBe(authorOf(null))
        expect(authorOf(undefined)).toBe(authorOf(undefined))
        expect(authorOf(null)).not.toBe(authorOf(undefined))
        expect(authorOf(null)).toMatchObject({name: "[deleted]", gone: true})
    })
})
