// @vitest-environment jsdom
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, expect, it, vi} from "vitest"
import {createRef} from "react"
import LoopHud from "./LoopHud.tsx"

afterEach(cleanup)

it("shares the clock between practice and live play, keeping the map mounted through the result", () => {
    const map = createRef<HTMLCanvasElement>()
    const close = vi.fn()
    const props = {map, colours: ["blue", "orange"], flag: "fr", onClose: close}
    const hud = {shares: [0.65, 0.35], alive: true, hint: true, clock: {duration: 45, elapsed: -1.5}}
    const {rerender} = render(<LoopHud {...props} hud={null}/>)
    const canvas = map.current
    expect(canvas?.hidden).toBe(true)
    rerender(<LoopHud {...props} hud={hud} tools={<button>Tuning</button>}/>)
    expect(screen.getByRole("timer").textContent).toBe("0:45")
    expect(document.querySelector(".countdown-start")?.textContent).toBe("2")
    expect(screen.getByText("65%").parentElement?.className).toContain("loop-mine--lead")
    expect(screen.getByRole("button", {name: "Tuning"})).toBeTruthy()
    expect(canvas?.hidden).toBe(false)
    const follow = vi.fn()
    rerender(<LoopHud {...props} hud={{...hud, clock: {duration: 45, elapsed: 42}}} watching>
        <button onClick={follow}>Follow France</button>
    </LoopHud>)
    expect(screen.getByRole("timer", {name: "0:03"}).dataset.critical).toBe("true")
    expect(screen.getByText("Watching")).toBeTruthy()
    expect(document.querySelector(".loop-hint")).toBeNull()
    fireEvent.click(screen.getByRole("button", {name: "Follow France"}))
    expect(follow).toHaveBeenCalledOnce()
    fireEvent.click(screen.getByRole("button", {name: "Close"}))
    expect(close).toHaveBeenCalledOnce()
    rerender(<LoopHud {...props} hud={null}/>)
    expect(screen.queryByRole("timer")).toBeNull()
    expect(document.querySelector(".countdown-time-edge")).toBeNull()
    expect(map.current).toBe(canvas)
    expect(canvas?.hidden).toBe(true)
})
