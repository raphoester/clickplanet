// @vitest-environment jsdom
import {afterEach, describe, expect, it, onTestFinished, vi} from 'vitest'
import {act, cleanup, fireEvent, render, screen} from '@testing-library/react'
import {ReactElement} from 'react'
import ClickBudgetMeter, {DOCK_DRAWN_HEIGHT} from './ClickBudgetMeter.tsx'
import {BUBBLE_MS} from '@clickplanet/ui/Bubble.tsx'
import {useRefusedClicks} from '../clicks/refusedClicksStore.ts'
import {ClickBudget} from "../../backends/clickBudget.ts"
import {useClickBudget} from "../clicks/clickBudgetStore.ts"
import {Countries} from "../../domain/countries.ts"
import {useScreen} from "../hud/screenStore.ts"
import {NARROW_DOCK} from "../compact.ts"

vi.mock("../share/deliverShare.ts", async (original) => ({
    ...await original<typeof import("../share/deliverShare.ts")>(),
    linkDeliveryOffered: vi.fn(() => "copy"),
    deliverLink: vi.fn(),
}))

const {deliverLink} = await import("../share/deliverShare.ts")
const deliver = vi.mocked(deliverLink)

const FRANCE = Countries.get("fr")!

afterEach(() => {
    cleanup()
    useScreen.setState(useScreen.getInitialState(), true)
    useRefusedClicks.setState(useRefusedClicks.getInitialState(), true)
    useClickBudget.setState({budget: undefined})
})

function budgeted(budget: ClickBudget, element: ReactElement): ReactElement {
    act(() => useClickBudget.setState({budget}))
    return element
}

function reading(overrides: Partial<ClickBudget> = {}): ClickBudget {
    return {tokens: 4, capacity: 10, perSecond: 1, readAt: performance.now(), ...overrides}
}

const STOPPED_AT_MS = 60_000

// The meter draws the bank at the clock's time, which runs on after the reading: on a loaded run, past a fraction's
// margin. Stopped at a whole millisecond, the clock steps by exact seconds: from 12345.678, 3s on was 2.9999999s, and
// the bank 4.9999999.
function stoppedClock() {
    const clock = vi.spyOn(performance, "now").mockReturnValue(STOPPED_AT_MS)
    onTestFinished(() => clock.mockRestore())
    return clock
}

const meter = () => screen.getByRole("meter")
const pips = () => Array.from(document.querySelectorAll(".click-budget-pip"))
const tokens = () => meter().style.getPropertyValue("--click-budget-tokens")

describe("ClickBudgetMeter", () => {
    it("says the map is frozen in place of the clicks, and when the next season starts", () => {
        render(budgeted(reading(), <ClickBudgetMeter frozen={{nextSeason: {number: 1, startsAt: Date.now() + 2 * 3600_000}, country: FRANCE, address: {code: "fr"}}}/>))

        expect(screen.queryByRole("meter")).toBeNull()
        expect(screen.getByRole("status").textContent).toContain("The map is frozen")
        expect(screen.getByText(/Season 1 starts in/)).toBeTruthy()
        expect(screen.getByRole("timer").textContent).toMatch(/^(1h 59m|2h 00m)/)
    })

    it("says the map is frozen with no countdown when no season is planned", () => {
        render(budgeted(reading(), <ClickBudgetMeter frozen={{country: FRANCE, address: {code: "fr"}}}/>))

        expect(screen.getByRole("status").textContent).toBe("The map is frozen")
    })

    it("invites friends to the flag played on a frozen map, with the next season in the text", async () => {
        deliver.mockResolvedValue("copied")
        render(<ClickBudgetMeter frozen={{
            nextSeason: {number: 1, startsAt: Date.now() + 3600_000}, country: FRANCE, address: {code: "fr", name: "Ada Lovelace"},
        }}/>)

        fireEvent.click(screen.getByRole("button", {name: "Invite"}))

        expect(deliver).toHaveBeenCalledWith("copy", "https://clickplanet.lol/r?f=fr&r=Ada-Lovelace",
            "Season 1 starts on a blank map. Play for France on ClickPlanet!")
        expect(await screen.findByRole("button", {name: "Copied!"})).toBeTruthy()
    })

    it("offers the Discord the game offers on a frozen map, and none when it offers nothing", () => {
        const {unmount} = render(<ClickBudgetMeter frozen={{country: FRANCE, address: {code: "fr"}}} discord={{serverUrl: "https://discord.com/channels/1/2"}} compact/>)
        expect(screen.getByRole("link", {name: "Open Discord"}).getAttribute("href")).toBe("https://discord.com/channels/1/2")

        unmount()
        render(<ClickBudgetMeter frozen={{country: FRANCE, address: {code: "fr"}}} discord={{}} compact/>)
        expect(screen.queryByRole("link", {name: "Open Discord"})).toBeNull()
        expect(screen.queryByRole("button", {name: "Join Discord"})).toBeNull()
    })

    it("shows nothing against a server that reports no allowance", () => {
        const {container} = render(<ClickBudgetMeter/>)
        expect(container.innerHTML).toBe("")
    })

    it("shows the clicks in hand, to a tenth of a click", () => {
        stoppedClock()
        render(budgeted(reading({tokens: 6.47}), <ClickBudgetMeter/>))

        expect(screen.getByText("6.4")).toBeTruthy()
        expect(meter().getAttribute("aria-valuenow")).toBe("6.4")
    })

    it("shows a whole bank with its tenth too", () => {
        stoppedClock()
        render(budgeted(reading({tokens: 6}), <ClickBudgetMeter/>))

        expect(screen.getByText("6.0")).toBeTruthy()
    })

    it("says the price of a click while the last one took half a click inside a ring still on", () => {
        const clock = stoppedClock()
        render(budgeted(reading({rally: {cost: 0.5, until: STOPPED_AT_MS + 1_000}}), <ClickBudgetMeter/>))

        const chip = screen.getByRole("img", {name: "Rally: inside the ring, a click costs 0.5"})
        expect(chip.textContent).toBe("0.5 per click")
        expect(chip.hidden).toBe(false)

        clock.mockReturnValue(STOPPED_AT_MS + 1_000)
        return vi.waitFor(() => expect(chip.hidden).toBe(true))
    })

    it("asks for no frame once the bank is full: nothing on it moves", () => {
        stoppedClock()
        const frames = vi.spyOn(window, "requestAnimationFrame")
        onTestFinished(() => frames.mockRestore())
        render(budgeted(reading({tokens: 10}), <ClickBudgetMeter/>))

        expect(screen.getByText("10.0")).toBeTruthy()
        expect(frames).not.toHaveBeenCalled()
    })

    it("draws on every frame while the bank fills", () => {
        stoppedClock()
        const frames = vi.spyOn(window, "requestAnimationFrame")
        onTestFinished(() => frames.mockRestore())
        render(budgeted(reading(), <ClickBudgetMeter/>))

        expect(frames).toHaveBeenCalled()
    })

    it("hides a rally's price when its ring ends, on a full bank too", () => {
        const clock = stoppedClock()
        vi.useFakeTimers({toFake: ["setTimeout", "clearTimeout"]})
        try {
            render(budgeted(reading({tokens: 10, rally: {cost: 0.5, until: STOPPED_AT_MS + 1_000}}), <ClickBudgetMeter/>))
            const chip = screen.getByRole("img", {name: "Rally: inside the ring, a click costs 0.5"})
            expect(chip.hidden).toBe(false)

            clock.mockReturnValue(STOPPED_AT_MS + 1_000)
            act(() => void vi.advanceTimersByTime(1_000))
            expect(chip.hidden).toBe(true)
        } finally {
            vi.useRealTimers()
        }
    })

    it("says nothing of a rally when the last click took a whole one", () => {
        render(budgeted(reading(), <ClickBudgetMeter/>))

        expect(document.querySelector<HTMLElement>(".click-budget-rally")?.hidden).toBe(true)
    })

    it("draws one pip per click the server will bank", () => {
        render(budgeted(reading({capacity: 5}), <ClickBudgetMeter/>))

        expect(pips()).toHaveLength(5)
        expect(meter().getAttribute("aria-valuemax")).toBe("5")
    })

    it("becomes one bar past the count a row of pips can show", () => {
        render(budgeted(reading({capacity: 40}), <ClickBudgetMeter/>))

        expect(pips()).toHaveLength(0)
        expect(document.querySelector(".click-budget-bar")).toBeTruthy()
    })

    it("hands the fraction to the CSS, which is what fills the next pip", () => {
        stoppedClock()
        render(budgeted(reading({tokens: 3.5}), <ClickBudgetMeter/>))
        expect(Number(tokens())).toBe(3.5)
    })

    it("each pip knows which click it stands for", () => {
        render(budgeted(reading({capacity: 4}), <ClickBudgetMeter/>))

        expect(pips().map(p => (p as HTMLElement).style.getPropertyValue("--click-budget-index")))
            .toEqual(["0", "1", "2", "3"])
    })

    it("warns when the wall is close", () => {
        render(budgeted(reading({tokens: 2}), <ClickBudgetMeter/>))
        expect(meter().classList.contains("click-budget-low")).toBe(true)
    })

    it.each([12, 32])("clears the empty and low warnings on refill with capacity %i", (capacity) => {
        const balance = (tokens: number) => reading({tokens, capacity, perSecond: 0})
        render(budgeted(balance(0), <ClickBudgetMeter/>))
        expect(meter().classList.contains("click-budget-empty")).toBe(true)

        act(() => useClickBudget.setState({budget: balance(3.9)}))
        expect(meter().classList.contains("click-budget-empty")).toBe(false)
        expect(meter().classList.contains("click-budget-low")).toBe(true)

        act(() => useClickBudget.setState({budget: balance(4)}))
        expect(meter().classList.contains("click-budget-low")).toBe(false)
    })

    it("says so when there is nothing left", () => {
        stoppedClock()
        render(budgeted(reading({tokens: 0}), <ClickBudgetMeter/>))

        expect(screen.getByText("0.0")).toBeTruthy()
        expect(meter().classList.contains("click-budget-empty")).toBe(true)
    })

    it("fades out when a full bucket has nothing to say", () => {
        render(budgeted(reading({tokens: 10}), <ClickBudgetMeter/>))

        expect(meter().classList.contains("click-budget-full")).toBe(true)
        expect(meter().classList.contains("click-budget-low")).toBe(false)
    })

    it("says when the next click comes back when it is slow to", () => {
        render(budgeted(reading({tokens: 0, capacity: 60, perSecond: 0.2}), <ClickBudgetMeter/>))

        expect(screen.getByText("+1 in 5s")).toBeTruthy()
    })

    it("counts down with clicks in hand too", () => {
        render(budgeted(reading({tokens: 20.5, capacity: 60, perSecond: 0.2}), <ClickBudgetMeter/>))

        expect(screen.getByText("+1 in 3s")).toBeTruthy()
    })

    it("says nothing about the next click at a full bucket", () => {
        render(budgeted(reading({tokens: 60, capacity: 60, perSecond: 0.2}), <ClickBudgetMeter/>))

        expect(document.querySelector(".click-budget-next")?.textContent).toBe("")
    })

    it("has no countdown when a click comes back every second", () => {
        render(budgeted(reading({tokens: 0}), <ClickBudgetMeter/>))

        expect(document.querySelector(".click-budget-next")).toBeNull()
    })

    it("fills a strip under a long bar once per click", () => {
        stoppedClock()
        render(budgeted(reading({tokens: 20.5, capacity: 60, perSecond: 0.2}), <ClickBudgetMeter/>))

        expect(Number(meter().style.getPropertyValue("--click-budget-next"))).toBe(0.5)
    })

    it("replays the refill between two readings instead of waiting for one", async () => {
        const clock = stoppedClock()

        render(budgeted(reading({tokens: 2}), <ClickBudgetMeter/>))
        expect(screen.getByText("2.0")).toBeTruthy()

        clock.mockReturnValue(STOPPED_AT_MS + 2_500)
        await vi.waitFor(() => expect(screen.getByText("4.5")).toBeTruthy())
    })
})

describe("ClickBudgetMeter and the price", () => {
    const slowed = {slowdown: 4, share: 0.98}

    it("says the refill is slower for a country that holds much of the map", () => {
        render(budgeted(reading({price: slowed}), <ClickBudgetMeter/>))

        expect(screen.getByRole("img", {name: "Refills 4× slower"}).textContent).toBe("4× slower")
    })

    it("says it in short on a phone", () => {
        render(budgeted(reading({price: slowed}), <ClickBudgetMeter compact/>))

        expect(screen.getByRole("img", {name: "Refills 4× slower"}).textContent).toBe("4×")
    })

    it("says it in short in the narrow dock of a small desktop", () => {
        vi.stubGlobal("matchMedia", (query: string) => ({matches: query === NARROW_DOCK}))
        render(budgeted(reading({price: slowed}), <ClickBudgetMeter/>))
        vi.unstubAllGlobals()

        expect(screen.getByRole("img", {name: "Refills 4× slower"}).textContent).toBe("4×")
    })

    it("tells the chat's peek how tall the dock is, so the peek sits above it when the countdown goes under the chip", () => {
        const box = vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValue(new DOMRect(12, 685, 366, 82.6))
        const height = () => document.documentElement.style.getPropertyValue(DOCK_DRAWN_HEIGHT)

        const {unmount} = render(budgeted(reading({price: slowed}), <ClickBudgetMeter compact/>))
        expect(height()).toBe("83px")

        unmount()
        expect(height()).toBe("")
        box.mockRestore()
    })

    it("keeps the slowdown out of the meter, which is a reading", () => {
        render(budgeted(reading({price: slowed}), <ClickBudgetMeter/>))

        expect(meter().querySelector(".click-budget-toll")).toBeNull()
    })

    it("says nothing about price at the plain rate", () => {
        render(budgeted(reading({price: {slowdown: 1, share: 0.01, next: {share: 0.1, slowdown: 2}}}), <ClickBudgetMeter/>))

        expect(document.querySelector(".click-budget-toll")).toBeNull()
    })

    it("shakes on each refused click, and not before", () => {
        render(budgeted(reading({tokens: 0}), <ClickBudgetMeter/>))
        expect(meter().classList.contains("click-budget-refused")).toBe(false)

        act(() => useRefusedClicks.getState().refuse())
        expect(meter().classList.contains("click-budget-refused")).toBe(true)

        fireEvent.animationEnd(meter())
        expect(meter().classList.contains("click-budget-refused")).toBe(false)

        act(() => useRefusedClicks.getState().refuse())
        expect(meter().classList.contains("click-budget-refused")).toBe(true)
    })

    it("says for a while until when a click for another flag is locked out", () => {
        vi.useFakeTimers()
        try {
            render(budgeted(reading(), <ClickBudgetMeter/>))

            act(() => useRefusedClicks.getState().lockOut({countryId: "de", changeableAt: Date.now() + 3600_000}))
            expect(screen.getByRole("status").textContent).toMatch(/^You play for Germany until /)

            act(() => void vi.advanceTimersByTime(BUBBLE_MS))
            expect(screen.queryByRole("status")).toBeNull()
        } finally {
            vi.useRealTimers()
        }
    })

    it("says for a while, with a shake, to take a tile next to the flag's land while the reach plays", () => {
        vi.useFakeTimers()
        try {
            render(budgeted(reading(), <ClickBudgetMeter/>))

            act(() => useRefusedClicks.getState().refuseOutOfReach())
            expect(screen.getByRole("status").textContent).toBe("Take a tile next to your land")
            expect(meter().classList.contains("click-budget-refused")).toBe(true)

            act(() => void vi.advanceTimersByTime(BUBBLE_MS))
            expect(screen.queryByRole("status")).toBeNull()
        } finally {
            vi.useRealTimers()
        }
    })
})

describe("ClickBudgetMeter for a guest", () => {
    it("offers to click faster by signing in, at the server's multiplier", () => {
        const onSignIn = vi.fn()
        render(budgeted(reading({linkedMultiplier: 2}), <ClickBudgetMeter onSignIn={onSignIn}/>))

        fireEvent.click(screen.getByRole("button", {name: "Sign in: clicks 2× faster"}))

        expect(onSignIn).toHaveBeenCalledTimes(1)
    })

    it("keeps the offer out of the meter itself, which is a reading", () => {
        render(budgeted(reading({linkedMultiplier: 2}), <ClickBudgetMeter onSignIn={vi.fn()}/>))

        expect(meter().querySelector("button")).toBeNull()
    })

    it("offers nothing to a player who is not a guest", () => {
        render(budgeted(reading({linkedMultiplier: 2}), <ClickBudgetMeter/>))

        expect(screen.queryByRole("button")).toBeNull()
    })

    it("offers nothing when the server grants nothing for signing in", () => {
        render(budgeted(reading(), <ClickBudgetMeter onSignIn={vi.fn()}/>))

        expect(screen.queryByRole("button")).toBeNull()
    })

    it("leaves the offer to the clicks panel when the line already says the refill is slower", () => {
        render(budgeted(reading({linkedMultiplier: 2, price: {slowdown: 4, share: 0.98}}), <ClickBudgetMeter onSignIn={vi.fn()}/>))

        expect(screen.queryByRole("button", {name: /Sign in/})).toBeNull()
    })

    it("leaves the offer to the clicks panel on a phone", () => {
        render(budgeted(reading({linkedMultiplier: 2}), <ClickBudgetMeter compact onSignIn={vi.fn()}/>))

        expect(screen.queryByRole("button", {name: /Sign in/})).toBeNull()
    })

    it("offers a guest who shares its bank one of its own", () => {
        render(budgeted(reading({linkedMultiplier: 2, sharedWith: "guests"}), <ClickBudgetMeter onSignIn={vi.fn()}/>))

        expect(screen.getByRole("button", {name: "Sign in: your own clicks"})).toBeTruthy()
    })

    it("offers a guest in its fast start to keep the speed it has", () => {
        render(budgeted(reading({linkedMultiplier: 2, fastStart: true}), <ClickBudgetMeter onSignIn={vi.fn()}/>))

        expect(screen.getByRole("button", {name: "Sign in: keep this speed"})).toBeTruthy()
    })
})

describe("ClickBudgetMeter's shared bucket", () => {
    it("says nothing about a player's own bucket", () => {
        render(budgeted(reading(), <ClickBudgetMeter/>))

        expect(document.querySelector(".click-budget-shared")).toBeNull()
    })

    it("says who else spends from it", () => {
        const {rerender} = render(budgeted(reading({sharedWith: "guests"}), <ClickBudgetMeter/>))
        expect(screen.getByRole("img", {name: "Shared with the guests on your network"})).toBeTruthy()

        rerender(budgeted(reading({sharedWith: "network"}), <ClickBudgetMeter/>))
        expect(screen.getByRole("img", {name: "Shared with everyone on your network"})).toBeTruthy()
    })
})

describe("ClickBudgetMeter's dock", () => {
    it("puts it after the reading, in the one panel", () => {
        render(budgeted(reading(), <ClickBudgetMeter><p>held</p></ClickBudgetMeter>))

        const dock = document.querySelector(".click-budget-dock")!
        const children = Array.from(dock.children)
        expect(children.indexOf(document.querySelector(".click-budget-shell")!))
            .toBeLessThan(children.indexOf(screen.getByText("held")))
    })

    it("still holds it against a server that reports no allowance", () => {
        render(<ClickBudgetMeter><p>held</p></ClickBudgetMeter>)

        expect(screen.getByText("held")).toBeTruthy()
        expect(screen.queryByRole("meter")).toBeNull()
    })
})

describe("ClickBudgetMeter and your clicks", () => {
    it("opens them from the reading", () => {
        render(budgeted(reading(), <ClickBudgetMeter popover={<p>steps</p>}/>))

        const open = screen.getByRole("button", {name: "Your clicks"})
        expect(open.getAttribute("aria-expanded")).toBe("false")
        expect(meter().contains(open)).toBe(false)

        fireEvent.click(open)
        expect(useScreen.getState().popovers.clicks).toBe(true)
    })

    it("shows them over the dock on a desktop, and closes them on Escape", () => {
        useScreen.setState({popovers: {season: false, battle: false, clicks: true, bonuses: false}})
        render(budgeted(reading(), <ClickBudgetMeter popover={<p>steps</p>}/>))

        expect(screen.getByText("steps")).toBeTruthy()
        expect(screen.getByRole("button", {name: "Your clicks"}).getAttribute("aria-expanded")).toBe("true")

        fireEvent.keyDown(document, {key: "Escape"})
        expect(screen.queryByText("steps")).toBeNull()
        expect(useScreen.getState().popovers.clicks).toBe(false)
    })

    it("leaves them to a sheet on a phone", () => {
        useScreen.setState({sheet: "clicks"})
        render(budgeted(reading(), <ClickBudgetMeter compact popover={<p>steps</p>}/>))

        expect(screen.queryByText("steps")).toBeNull()
    })
})
