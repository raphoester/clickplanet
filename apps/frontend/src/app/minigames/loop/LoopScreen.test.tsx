// @vitest-environment jsdom
import {act, cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import {afterEach, expect, it, vi} from "vitest"
import {t} from "../../../i18n/page.ts"
import LoopScreen from "./LoopScreen.tsx"
import {type BattleView, startRound} from "./view.ts"

vi.mock("../../../i18n/load.ts", () => ({provinceNamesOf: async () => ({english: {}, own: {}})}))
vi.mock("./view.ts", () => ({preloadGlobe: vi.fn(), releaseGlobe: vi.fn(), startRound: vi.fn()}))

afterEach(cleanup)

it("keeps the count-in paused if tuning opens before the practice board arrives", async () => {
    let ready!: (view: BattleView) => void
    vi.mocked(startRound).mockReturnValueOnce(new Promise(resolve => { ready = resolve }))
    const view = {
        colours: ["blue", "orange"],
        start: vi.fn(), setLevel: vi.fn(), setPaused: vi.fn(), dispose: vi.fn(),
    }
    const {unmount} = render(<LoopScreen onLeave={vi.fn()}/>)
    fireEvent.click(screen.getByRole("button", {name: t("loopTest.play")}))
    expect(screen.getByRole("status").textContent).toBe(t("common.loading"))
    fireEvent.click(screen.getByRole("button", {name: "Tuning"}))
    await act(async () => ready(view as unknown as BattleView))
    expect(view.setPaused).toHaveBeenLastCalledWith(true)
    expect(view.setPaused.mock.invocationCallOrder[0]).toBeLessThan(view.start.mock.invocationCallOrder[0])
    const tuning = within(document.querySelector<HTMLElement>(".loop-tuning")!)
    fireEvent.click(tuning.getByRole("button", {name: t("common.close")}))
    expect(view.setPaused).toHaveBeenLastCalledWith(false)
    expect(startRound).toHaveBeenCalledOnce()
    expect(view.start).toHaveBeenCalledOnce()

    const update = vi.mocked(startRound).mock.calls[0][4]
    act(() => update({clock: {duration: 120, elapsed: -2}, shares: [0.2, 0.1], alive: true, hint: true}))
    expect(screen.getByRole("timer").textContent).toBe("2:00")
    expect(document.querySelector(".countdown-start")?.textContent).toBe("2")
    unmount()
    expect(view.dispose).toHaveBeenCalledOnce()
})
