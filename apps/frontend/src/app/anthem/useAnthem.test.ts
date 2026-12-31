// @vitest-environment jsdom
import {afterEach, beforeEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, renderHook} from "@testing-library/react"
import {HOLD_MS} from "../../domain/anthemLeader.ts"
import {Countries} from "../../domain/countries.ts"
import {LeaderboardEntry} from "../../domain/leaderboard.ts"
import {CountryOrder} from "../../domain/race.ts"
import {DEFAULT_SOUND_SETTINGS} from "../../domain/soundSettings.ts"
import {FlagCatalog} from "../../domain/flags.ts"
import {useFlags} from "../flags/flagsStore.ts"
import {ANTHEMS} from "./anthemsAsset.ts"
import {useAnthem} from "./useAnthem.ts"
import {useSoundSettings} from "../sound/soundSettingsStore.ts"
import {setWorldAudioPaused} from "../sound/worldAudio.ts"

type Shown = {board: LeaderboardEntry[], order: CountryOrder}

const board = (...codes: string[]): LeaderboardEntry[] =>
    codes.map((code, index) => ({country: Countries.get(code)!, tiles: 100 - index}))
const follow = (shown: Shown) =>
    renderHook(({board, order}: Shown) => useAnthem(board, order), {initialProps: shown})

beforeEach(() => {
    useSoundSettings.setState({settings: DEFAULT_SOUND_SETTINGS})
    vi.useFakeTimers({now: 0})
})

afterEach(() => {
    cleanup()
    setWorldAudioPaused(false)
    vi.restoreAllMocks()
    vi.useRealTimers()
    useFlags.setState({catalog: FlagCatalog.BUILT_IN})
})

const EMPIRE = "r-jz9cwqzp0k"
const sold = (anthem?: string) => FlagCatalog.BUILT_IN.withFlags([{
    code: EMPIRE, name: "Heiliges Römisches Reich", closed: false,
    sold: {picture: {url: "x.png", width: 768, height: 512, stretch: false, focusX: 0.5, focusY: 0.5}, endsAt: 0, ...anthem ? {anthem} : {}},
}])

describe("useAnthem", () => {
    it("silences the anthem immediately for the match and respects a mute on return", () => {
        const {result} = follow({board: board("fr"), order: "points"})
        const setAudible = vi.spyOn(result.current.player, "setAudible")
        setWorldAudioPaused(true)
        expect(setAudible).toHaveBeenLastCalledWith(false, true)
        setWorldAudioPaused(false)
        expect(setAudible).toHaveBeenLastCalledWith(true, false)

        setWorldAudioPaused(true)
        act(() => useSoundSettings.setState({settings: {...DEFAULT_SOUND_SETTINGS, enabled: false}}))
        setWorldAudioPaused(false)
        expect(setAudible).toHaveBeenLastCalledWith(false, false)
    })

    it("plays nothing before there is a board", () => {
        const {result} = follow({board: [], order: "points"})
        expect(result.current.code).toBeUndefined()
    })

    it("loads Aurora when Antarctica leads the board", () => {
        const {result, rerender} = follow({board: [], order: "points"})
        const setTrack = vi.spyOn(result.current.player, "setTrack")
        rerender({board: board("aq", "fr"), order: "points"})
        expect(setTrack).toHaveBeenLastCalledWith(ANTHEMS.aq.url)
        expect(result.current.title).toBe("Aurora")
    })

    it("plays the leader of the order picked, at once", () => {
        const {result, rerender} = follow({board: board("pl", "fr", "pt"), order: "points"})
        expect(result.current.code).toBe("pl")

        rerender({board: board("pt", "pl", "fr"), order: "tiles"})
        expect(result.current.code).toBe("pt")

        rerender({board: board("pl", "fr", "pt"), order: "points"})
        expect(result.current.code).toBe("pl")
    })

    it("plays the recording a sold flag's holder chose, and none for none", () => {
        useFlags.setState({catalog: sold("de")})
        const leading = [{country: {code: EMPIRE}, tiles: 100}]
        const {result} = follow({board: leading, order: "tiles"})
        expect(result.current.code).toBe(EMPIRE)
        expect(result.current.title).toBe("Das Lied der Deutschen")

        act(() => useFlags.setState({catalog: sold("aq")}))
        expect(result.current.code).toBe(EMPIRE)
        expect(result.current.title).toBe("Aurora")
        expect(result.current.credit?.artist).toBe("Scott Buckley")

        act(() => useFlags.setState({catalog: sold()}))
        expect(result.current.title).toBeUndefined()
        expect(result.current.credit).toBeUndefined()
    })

    it("still holds a new leader of the same order", () => {
        const {result, rerender} = follow({board: board("pt", "hu"), order: "tiles"})

        rerender({board: board("hu", "pt"), order: "tiles"})
        expect(result.current.code).toBe("pt")

        act(() => vi.advanceTimersByTime(HOLD_MS - 1000))
        expect(result.current.code).toBe("pt")

        act(() => vi.advanceTimersByTime(1000))
        expect(result.current.code).toBe("hu")
    })
})
