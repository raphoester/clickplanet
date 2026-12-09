// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {act, cleanup, render, screen} from "@testing-library/react"
import {ConnectionHealth, ConnectionSource, DOWN_AFTER_MISSES} from "@clickplanet/net/connection.ts"
import ConnectionLost from "@clickplanet/ui/ConnectionLost.tsx"
import {useConnection} from "@clickplanet/ui/useConnection.ts"

afterEach(cleanup)

function Probe({source}: {source: ConnectionSource}) {
    return useConnection(source) === "down" ? <ConnectionLost><strong>Connection lost</strong> Check your network</ConnectionLost> : null
}

describe("useConnection", () => {
    it("raises the card while the server cannot be reached, and drops it on the first answer", () => {
        const health = new ConnectionHealth()
        render(<Probe source={health}/>)
        expect(screen.queryByRole("alert")).toBeNull()

        act(() => {
            for (let i = 0; i < DOWN_AFTER_MISSES; i++) health.missed()
        })
        expect(screen.getByRole("alert").textContent).toContain("Connection lost")

        act(() => health.reached())
        expect(screen.queryByRole("alert")).toBeNull()
    })
})
