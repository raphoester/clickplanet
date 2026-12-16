// @vitest-environment jsdom
import {cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, expect, it, vi} from "vitest"
import {useSoundSettings} from "../sound/soundSettingsStore.ts"
import MatchHeader, {MatchLoading} from "./MatchHeader.tsx"

const original = useSoundSettings.getState().settings
afterEach(() => {
    cleanup()
    useSoundSettings.getState().setSettings(original)
})

it("keeps the sound and exit controls available without a clock", () => {
    const leave = vi.fn()
    useSoundSettings.getState().setSettings({...original, enabled: true})
    const {rerender} = render(<MatchLoading onClose={leave}/>)
    expect(screen.getByRole("status").textContent).toBe("Loading…")
    fireEvent.click(screen.getByRole("button", {name: "Sound off"}))
    expect(useSoundSettings.getState().settings).toEqual({...original, enabled: false})
    rerender(<MatchHeader status="Watching" onClose={leave}/>)
    expect(screen.queryByRole("timer")).toBeNull()
    fireEvent.click(screen.getByRole("button", {name: "Sound on"}))
    expect(useSoundSettings.getState().settings.enabled).toBe(true)
    fireEvent.click(screen.getByRole("button", {name: "Close"}))
    expect(leave).toHaveBeenCalledOnce()
})
