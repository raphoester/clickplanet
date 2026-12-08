// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import {FlagList} from "./FlagList.tsx"

const VALUES = [
    {code: "fr", name: "France"},
    {code: "jp", name: "Japan"},
    {code: "de", name: "Germany"},
]

afterEach(cleanup)

describe("FlagList", () => {
    it("filters the list as you type, without case or accents", () => {
        render(<FlagList values={VALUES} full={new Set()} onChange={vi.fn()}/>)

        fireEvent.change(screen.getByPlaceholderText("Search a country"), {target: {value: "jAp"}})

        expect(screen.getAllByRole("option").map((o) => o.textContent)).toEqual(["Japan"])
    })

    it("lists the open flags first and the full ones last", () => {
        render(<FlagList values={VALUES} full={new Set(["fr"])} onChange={vi.fn()}/>)

        expect(screen.getAllByRole("option").map((o) => o.textContent)).toEqual(["Japan", "Germany", "FranceFull"])
    })

    it("marks a full flag and does not choose it", () => {
        const onChange = vi.fn()
        render(<FlagList values={VALUES} full={new Set(["fr"])} onChange={onChange}/>)

        fireEvent.click(screen.getByRole("option", {name: /France/}))
        fireEvent.click(screen.getByRole("option", {name: /Japan/}))

        expect(screen.getByRole("option", {name: /France/}).getAttribute("aria-disabled")).toBe("true")
        expect(onChange).toHaveBeenCalledOnce()
        expect(onChange).toHaveBeenCalledWith(VALUES[1])
    })
})
