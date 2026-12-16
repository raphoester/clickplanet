// @vitest-environment jsdom
import {readFileSync} from "node:fs"
import {cleanup, render} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"

const css = (name: string) => readFileSync(`src/app/minigames/${name}`, "utf8")

describe("the loop's ping chip", () => {
    afterEach(cleanup)

    it.each([["loop/loop.css", "ping.css"], ["ping.css", "loop/loop.css"]])("lets a tap through to the game (%s, then %s)", (first, second) => {
        const {container} = render(<>
            <style>{css(first)}</style>
            <style>{css(second)}</style>
            <div className="loop-side"><span className="ping-chip loop-ping"/></div>
        </>)
        expect(getComputedStyle(container.querySelector(".ping-chip")!).pointerEvents).toBe("none")
    })
})
