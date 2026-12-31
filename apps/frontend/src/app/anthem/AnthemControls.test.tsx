// @vitest-environment jsdom
import {afterEach, expect, it} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import {Countries} from "../../domain/countries.ts"
import {CountryOrder} from "../../domain/race.ts"
import AnthemControls from "./AnthemControls.tsx"
import {useAnthem} from "./useAnthem.ts"

afterEach(cleanup)

function Leader({code, order}: {code: string, order: CountryOrder}) {
    const anthem = useAnthem([{country: Countries.get(code)!, tiles: 100}], order)
    return <AnthemControls anthem={anthem}/>
}

it("credits the recording in the leader's player as the board changes", () => {
    const {rerender} = render(<Leader code="aq" order="points"/>)
    expect(screen.getByText("Aurora")).toBeTruthy()
    expect(screen.getByText("Antarctica")).toBeTruthy()
    expect(screen.getByRole("link", {name: "Scott Buckley"}).getAttribute("href"))
        .toBe("https://www.scottbuckley.com.au/library/aurora/")
    expect(screen.getByRole("link", {name: "CC BY 4.0"}).getAttribute("href"))
        .toBe("https://creativecommons.org/licenses/by/4.0/")
    expect(screen.queryByText("US Navy Band")).toBeNull()

    rerender(<Leader code="fr" order="tiles"/>)
    expect(screen.getByText("US Navy Band")).toBeTruthy()
    expect(screen.queryByRole("link")).toBeNull()
})
