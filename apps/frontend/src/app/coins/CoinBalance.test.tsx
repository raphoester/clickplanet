// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {cleanup, render, screen} from "@testing-library/react"
import CoinBalance from "./CoinBalance.tsx"
import {useCoins} from "./coinsStore.ts"

afterEach(() => {
    cleanup()
    useCoins.setState(useCoins.getInitialState(), true)
})

describe("CoinBalance", () => {
    it("shows the balance read in its pill", () => {
        useCoins.setState({balance: 350})

        render(<CoinBalance/>)

        expect(screen.getByRole("button").querySelector(".pill-number")?.textContent).toBe("350")
    })

    it("shows nothing before the read", () => {
        const {container} = render(<CoinBalance/>)

        expect(container.textContent).toBe("")
    })
})
