// @vitest-environment jsdom
import {afterEach, describe, expect, it} from "vitest"
import {act, cleanup, renderHook} from "@testing-library/react"
import {Countries} from "../domain/countries.ts"
import {COUNTRY_STORAGE_KEY} from "./countryPreference.ts"
import {useCountry, useKeepCountry, usePlayingCountry} from "./countryStore.ts"

afterEach(() => {
    cleanup()
    useCountry.setState(useCountry.getInitialState(), true)
    localStorage.clear()
})

describe("useKeepCountry", () => {
    it("shows a temporary allegiance across the app without making it the next session's country", () => {
        const {result, rerender, unmount} = renderHook(({code}: {code?: string}) => {
            useKeepCountry()
            return usePlayingCountry(code)
        }, {initialProps: {code: "fr"} as {code?: string}})
        const kept = () => JSON.parse(localStorage.getItem(COUNTRY_STORAGE_KEY)!).code
        expect(kept()).toBe("fr")
        rerender({code: "void"})
        expect(result.current.code).toBe("void")
        expect(useCountry.getState().country.code).toBe("void")
        expect(kept()).toBe("fr")
        rerender({})
        expect(result.current.code).toBe("fr")
        rerender({code: "de"})
        expect(kept()).toBe("de")
        rerender({code: "void"})
        unmount()
        expect(useCountry.getState().country.code).toBe("de")
    })

    it("keeps nothing before the page renders, then the country played and each one chosen", () => {
        expect(localStorage.getItem(COUNTRY_STORAGE_KEY)).toBeNull()

        renderHook(() => useKeepCountry())
        expect(JSON.parse(localStorage.getItem(COUNTRY_STORAGE_KEY)!)).toEqual(useCountry.getState().country)

        act(() => useCountry.getState().choose(Countries.get("ie")!))
        expect(JSON.parse(localStorage.getItem(COUNTRY_STORAGE_KEY)!)).toMatchObject({code: "ie"})
    })
})
