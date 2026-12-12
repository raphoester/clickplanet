// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import WornLook from "./WornLook.tsx"
import {FakeAccountBackend} from "../../backends/fakeAccountBackend.ts"
import {FAKE_YOU} from "../../backends/fakeAccounts.ts"
import {FakeClipsBackend} from "../../backends/fakeClipsBackend.ts"
import {FakeEmailsBackend} from "../../backends/fakeEmailsBackend.ts"
import {FakeSupportBackend} from "../../backends/fakeSupportBackend.ts"
import {NameColor} from "../../backends/player.ts"
import {NoSession} from "../../backends/session.ts"
import {AccountStore} from "../account/accountStore.ts"
import ProfileModal from "../account/ProfileModal.tsx"
import {useBadges} from "../badges/badgesStore.ts"
import {useClickBudget} from "../clicks/clickBudgetStore.ts"
import ClickBudgetMeter from "../components/ClickBudgetMeter.tsx"
import {useCountry} from "../countryStore.ts"
import {useScreen} from "../hud/screenStore.ts"
import {YouPlace} from "../Menu.tsx"
import {useNameplates, useOwnNameplate} from "../nameplates/nameplatesStore.ts"
import PlayerCardPlace from "../players/PlayerCardPlace.tsx"
import {usePlayerCard} from "../players/playerCardStore.ts"
import SeasonChip, {SeasonDetails} from "../season/SeasonChip.tsx"
import PlayerTag from "../tags/PlayerTag.tsx"
import {playerTagWriter} from "../tags/playerTagWriter.tsx"
import {nameOf} from "./collection/catalog.ts"
import {useCosmetics} from "./cosmeticsStore.ts"
import {useWorn} from "./wornStore.ts"

const {offered, discover} = vi.hoisted(() => ({
    offered: new Set<string>(),
    discover: vi.fn(() => true),
}))
vi.mock("./discover.ts", () => ({useDiscoverable: (itemId: string) => offered.has(itemId), discover}))

const ana = {accountId: "ana", name: "آنا", color: NameColor.PINK, guest: false, admin: true, countryCode: "fr"}
const title = {id: "settler", name: "Settler"}
const info = {name: ana.name, color: ana.color, guest: false, admin: true, tilesTaken: 100, streakCurrent: 1,
    streakBest: 2, freezesHeld: 0, frozenDays: [], titles: [title], playsFor: [], playsAgainst: [], pastNames: []}
const button = (name: string) => screen.getByRole("button", {name})
const countrySet = {
    productId: "pack.pl", country: "pl", liveMode: false, currency: "eur", amount: 500,
    items: [{slot: "emotes", itemId: "emotes.pl"}, {slot: "frame", itemId: "frame.pl"}, {slot: "effect", itemId: "effect.pl"}],
} as const

afterEach(() => {
    cleanup()
    useCosmetics.setState(useCosmetics.getInitialState(), true)
    useWorn.getState().serve()
    offered.clear()
    discover.mockReset().mockReturnValue(true)
    useNameplates.getState().serve(undefined)
    useBadges.getState().serve(undefined)
    usePlayerCard.getState().close()
    useCountry.setState(useCountry.getInitialState())
    useScreen.setState(useScreen.getInitialState())
    useClickBudget.setState({budget: undefined})
})

describe("a public look", () => {
    it.each(["MoonlitVoyager", "أميرةالعالمالواسعالواسع"])("keeps the complete name %s on a framed centerpiece", name => {
        useWorn.getState().learn("ana", {nameplate: "nameplate.aurora", frame: "frame.orbit", badge: "badge.3"})
        useBadges.getState().wear("ana", title)
        const {container} = render(<WornLook accountId="ana" countryId="pl" name={name} onClose={vi.fn()}/>)
        expect(container.querySelector(".cosmetic-showcase .cosmetic-orbit")).not.toBeNull()
        expect(container.querySelector(".cosmetic-showcase bdi")?.textContent).toBe(name)
        expect(container.querySelector(".cosmetic-profile, .cosmetic-aurora, .click-plate")).toBeNull()
        expect(screen.getAllByText(name)).toHaveLength(1)
        expect(screen.getByRole("img", {name: "Settler"})).toBeTruthy()
        expect(screen.getByText("Season 3 supporter")).toBeTruthy()
        expect(screen.queryByRole("button")).toBeNull()
    })

    it("keeps the measured children and earned title through a late equip, flag change and removal", () => {
        useNameplates.setState({nameplates: {ana}})
        useBadges.getState().wear("ana", title)
        const tag = (countryId: string) => <div className="click-plate player-tag">
            <PlayerTag accountId="ana" countryId={countryId}/>
        </div>
        const {container, rerender} = render(tag("fr"))
        const pill = container.firstElementChild!
        const flag = () => pill.querySelector(".country-flag-sprite")!.getAttribute("style")
        const before = flag()
        const measured = () => [...pill.children].filter(element => !element.classList.contains("cosmetic-trim"))
            .map(element => [element.tagName, element.className, element.textContent])
        const children = measured()
        act(() => useWorn.getState().learn("ana", {nameplate: "nameplate.solar", frame: "frame.orbit", badge: "badge.3"}))
        expect(pill.firstElementChild?.matches(".cosmetic-trim.cosmetic-orbit[aria-hidden=true]")).toBe(true)
        expect(pill.querySelectorAll(".cosmetic-trim")).toHaveLength(1)
        expect(measured()).toEqual(children)
        act(() => useWorn.getState().learn("ana", {frame: "nameplate.solar"}))
        expect(pill.firstElementChild?.matches(".cosmetic-trim.cosmetic-solar[aria-hidden=true]")).toBe(true)
        expect(measured()).toEqual(children)
        expect(pill.querySelector("button, .cosmetic-frame, .cosmetic-pin, .cosmetic-showcase")).toBeNull()
        expect(screen.getByRole("img", {name: "Settler"}).parentElement).toBe(pill)
        expect(screen.getByText(ana.name).parentElement).toBe(pill)
        rerender(tag("de"))
        expect(flag()).not.toBe(before)
        act(() => useWorn.getState().learn("ana", {}))
        expect(pill.querySelector(".cosmetic-trim")).toBeNull()
        expect(pill.children).toHaveLength(3)
    })

    it("opens the normal card from a tag, keeps it on a failed handoff and resets attribution for other cards", async () => {
        useNameplates.setState({nameplates: {ana}})
        useBadges.getState().wear("ana", title)
        useWorn.getState().learn("ana", {nameplate: "nameplate.solar", frame: "frame.orbit", badge: "badge.season-2"})
        offered.add("nameplate.solar")
        offered.add("frame.orbit")
        render(<PlayerCardPlace backend={{playerInfo: async () => info}} reporter={new FakeSupportBackend()}/>)
        await act(async () => {
            const tag = playerTagWriter(() => undefined).write(document.createElement("div"), "ana", "fr")
            tag.flag("de")
            tag.open()
            tag.erase()
        })
        const card = screen.getByRole("dialog")
        expect(within(card).getByRole("img", {name: "Germany"})).toBeDefined()
        expect(within(card).getByRole("img", {name: "Admin"})).toBeDefined()
        expect(within(card).getByRole("group", {name: "Wearing Orbit"})).toBeDefined()
        expect(card.querySelectorAll(".worn-links button")).toHaveLength(1)
        expect(card.querySelector(".cosmetic-solar")).toBeNull()
        expect(card.querySelector(".worn-identity .click-plate")).toBeNull()
        expect(card.querySelector(".worn-identity bdi")?.textContent).toBe(ana.name)
        expect(card.querySelector(".cosmetic-orbit")).not.toBeNull()
        expect(screen.getByText("Season 2 supporter").querySelector(".cosmetic-pin")).not.toBeNull()
        expect(screen.queryByRole("button", {name: /pin/})).toBeNull()
        expect(discover).not.toHaveBeenCalled()

        discover.mockReturnValueOnce(false)
        fireEvent.click(button("Try on Orbit"))
        expect(discover).toHaveBeenLastCalledWith("frame.orbit", "tag")
        expect(screen.getByRole("dialog")).toBe(card)
        fireEvent.click(button("Try on Orbit"))
        expect(discover).toHaveBeenLastCalledWith("frame.orbit", "tag")
        expect(screen.queryByRole("dialog")).toBeNull()

        offered.add("badge.season-2")
        await act(async () => usePlayerCard.getState().open(ana))
        fireEvent.click(button("Try on Season 2 pin"))
        expect(discover).toHaveBeenLastCalledWith("badge.season-2", "profile")
        expect(screen.queryByRole("dialog")).toBeNull()
    })

    it("refreshes the public slots once when the card opens, even if the tag was cached", async () => {
        const getWornCosmetics = vi.fn(async () => new Map([["ana", {frame: "frame.orbit", emotes: "emotes.rivals"}]]))
        useWorn.getState().serve({getWornCosmetics})
        useWorn.getState().learn("ana", {frame: "frame.pl"})
        usePlayerCard.getState().open(ana)
        render(<PlayerCardPlace backend={{playerInfo: async () => info}} reporter={new FakeSupportBackend()}/>)
        expect(screen.getByRole("group", {name: `Wearing ${nameOf("frame.pl")}`})).toBeDefined()
        await screen.findByRole("group", {name: "Wearing Orbit"})
        expect(getWornCosmetics.mock.calls).toEqual([[["ana"]]])
        expect(screen.queryByText(/Rivals/)).toBeNull()
    })

    it("shows neither unknown designs nor other slots, and drops wear when a player is gone", async () => {
        useWorn.getState().learn("ana", {nameplate: "nameplate.solar", frame: "frame.unknown", badge: "emotes.rivals"})
        offered.add("nameplate.solar")
        usePlayerCard.getState().open(ana)
        render(<PlayerCardPlace backend={{playerInfo: async () => undefined}} reporter={new FakeSupportBackend()}/>)
        expect(document.querySelector(".worn-look")).toBeNull()
        act(() => useWorn.getState().learn("ana", {frame: "badge.3"}))
        expect(document.querySelector(".worn-look")).toBeNull()
        act(() => useWorn.getState().learn("ana", {nameplate: "nameplate.solar"}))
        expect(button("Try on Sunwing")).toBeDefined()
        await screen.findByText("This player is gone.")
        expect(document.querySelector(".worn-look")).toBeNull()
    })
})

async function ownProfile(name = "Mira") {
    const backend = new FakeAccountBackend()
    backend.offerSignIn()
    await backend.completeSignIn(name)
    vi.spyOn(backend, "me").mockResolvedValue({linked: ["google"]})
    const account = new AccountStore(backend, backend, backend, new NoSession(), {
        navigate: vi.fn(), remember: vi.fn(), claimFlag: vi.fn(), language: {language: "en", picked: false},
        optOutOfEmails: vi.fn(async () => {}),
    })
    return {account, playerInfo: {playerInfo: async () => undefined}, clips: new FakeClipsBackend(), emails: new FakeEmailsBackend()}
}

describe("the player's own look", () => {
    it("opens a legacy Poland design as one frame without a second country link", () => {
        useCosmetics.setState({offers: [countrySet]})
        useWorn.setState({byAccount: new Map([[FAKE_YOU, {nameplate: "nameplate.pl"}]])})
        offered.add("frame.pl")
        offered.add("nameplate.pl")
        render(<WornLook accountId={FAKE_YOU} countryId="pl" name="Mira" own onClose={vi.fn()}/>)
        expect(screen.getAllByRole("button")).toHaveLength(1)
        fireEvent.click(button(`View ${nameOf("frame.pl")}`))
        expect(discover).toHaveBeenCalledWith("frame.pl", "profile")
    })

    it("shows the named buyer in the dock and clears the sample at sign-out even with a cached name", () => {
        useClickBudget.setState({budget: {capacity: 10, tokens: 10, perSecond: 1, readAt: performance.now()}})
        useWorn.getState().learn(FAKE_YOU, {frame: "nameplate.aurora"})
        offered.add("nameplate.aurora")
        function Dock({name}: {name?: string}) {
            useOwnNameplate(name ? FAKE_YOU : undefined, name, NameColor.PINK)
            return <ClickBudgetMeter footer={<span>XP</span>}/>
        }
        const {rerender} = render(<Dock name="Mira"/>)
        const preview = button("View Polar ice")
        expect(within(preview).getByText("Mira")).toBeDefined()
        expect(preview.querySelector(".cosmetic-trim.cosmetic-aurora")).not.toBeNull()
        expect(discover).not.toHaveBeenCalled()
        fireEvent.click(preview)
        expect(discover).toHaveBeenCalledWith("nameplate.aurora", "profile")
        offered.add("frame.orbit")
        act(() => useWorn.getState().learn(FAKE_YOU, {frame: "frame.orbit", nameplate: "nameplate.aurora"}))
        const orbit = button("View Orbit")
        expect(orbit.querySelector(".cosmetic-trim.cosmetic-orbit")).not.toBeNull()
        expect(orbit.querySelector(".cosmetic-aurora")).toBeNull()
        fireEvent.click(orbit)
        expect(discover).toHaveBeenLastCalledWith("frame.orbit", "profile")
        offered.clear()
        rerender(<Dock name="Nina"/>)
        expect(screen.getByText("Nina").closest("button")).toBeNull()
        rerender(<Dock/>)
        expect(document.querySelector(".dock-tag")).toBeNull()
        expect(useNameplates.getState().nameplates[FAKE_YOU]?.name).toBe("Nina")
    })

    it("updates a single design live inside You, including before a name is chosen", async () => {
        render(<ProfileModal {...await ownProfile("")} country={{code: "pl"}} onClose={vi.fn()}/>)
        await screen.findByRole("region", {name: "Account"})
        act(() => useWorn.getState().learn(FAKE_YOU, {frame: "frame.pl", nameplate: "nameplate.pl"}))
        const look = await screen.findByRole("group", {name: `Wearing ${nameOf("frame.pl")}`})
        expect(look.querySelectorAll(".cosmetic-showcase .cosmetic-illustration.cosmetic-pl")).toHaveLength(1)
        expect(look.querySelector(".cosmetic-profile")).toBeNull()
        expect(within(look).getByText("You")).toBeDefined()
        expect(screen.queryByRole("button", {name: /View|Try on/})).toBeNull()
        act(() => useWorn.getState().learn(FAKE_YOU, {}))
        expect(document.querySelector(".worn-look")).toBeNull()
    })

    it("opens the exact piece from desktop You and keeps unavailable art visible", async () => {
        useWorn.getState().learn(FAKE_YOU, {frame: "nameplate.tidal", badge: "badge.0"})
        offered.add("nameplate.tidal")
        offered.add("frame.pl")
        const onClose = vi.fn()
        render(<ProfileModal {...await ownProfile()} country={{code: "fr"}} onClose={onClose}/>)
        const view = await screen.findByRole("button", {name: "View Tidal"})
        expect(document.querySelector(".cosmetic-showcase bdi")?.textContent).toBe("Mira")
        expect(screen.getByText("Season 0 supporter")).toBeDefined()
        expect(screen.queryByRole("button", {name: /pin|Poland/})).toBeNull()
        fireEvent.click(view)
        expect(discover).toHaveBeenCalledWith("nameplate.tidal", "profile")
        expect(onClose).toHaveBeenCalledOnce()
    })

    it("keeps the frame across phone tabs and offers the current country's matching item", async () => {
        useCosmetics.setState({offers: [countrySet]})
        useCountry.getState().choose({code: "pl"})
        useScreen.getState().openSheet("you")
        useWorn.getState().learn(FAKE_YOU, {frame: "frame.orbit"})
        offered.add("frame.pl")
        offered.add("frame.orbit")
        render(<YouPlace {...await ownProfile()}/>)
        await screen.findByRole("button", {name: "View Orbit"})
        fireEvent.click(screen.getByRole("tab", {name: "Account"}))
        expect(document.querySelector(".cosmetic-showcase bdi")?.textContent).toBe("Mira")
        discover.mockReturnValueOnce(false)
        fireEvent.click(button("View Orbit"))
        expect(useScreen.getState().sheet).toBe("you")
        fireEvent.click(button(`Try on ${nameOf("frame.pl")}`))
        expect(discover).toHaveBeenLastCalledWith("frame.pl", "country")
        expect(useScreen.getState().sheet).toBeUndefined()
    })

    it("uses the current offer's country and actual pieces, never an expired or already worn set", () => {
        const item = {slot: "frame", itemId: "nameplate.tidal"} as const
        const set = {...countrySet, country: "fr", items: [countrySet.items[0], item, countrySet.items[2]]}
        offered.add(item.itemId)
        useCosmetics.setState({offers: [countrySet, {...set, endsAt: Date.now() - 10}]})
        render(<WornLook accountId={FAKE_YOU} countryId="fr" name="Mira" own onClose={vi.fn()}/>)
        expect(screen.queryByRole("button")).toBeNull()
        act(() => useCosmetics.setState({offers: [countrySet, set]}))
        expect(button("Try on Tidal")).toBeDefined()
        act(() => useCosmetics.setState({collection: "ready", owned: [item]}))
        expect(button("View Tidal")).toBeDefined()
        act(() => useWorn.getState().learn(FAKE_YOU, {frame: item.itemId}))
        fireEvent.click(button("View Tidal"))
        expect(discover).toHaveBeenCalledWith(item.itemId, "profile")
    })
})

it("offers only this season's pin in details and closes just the successful entry point", () => {
    const season = {bookId: "season-4", number: 4, startsAt: Date.now() - 1000, endsAt: Date.now() + 60_000}
    offered.add("badge.3")
    useScreen.getState().openSheet("season")
    const sheet = render(<SeasonDetails season={season}/>)
    expect(screen.queryByRole("button", {name: /Try on/})).toBeNull()
    offered.add("badge.4")
    sheet.rerender(<SeasonDetails season={season}/>)
    fireEvent.click(button("Try on Season 4 pin"))
    expect(discover).toHaveBeenLastCalledWith("badge.4", "season")
    expect(useScreen.getState().sheet).toBeUndefined()
    sheet.unmount()

    offered.clear()
    offered.add("badge.season-4")
    render(<SeasonChip season={season} compact={false}/>)
    expect(screen.queryByRole("button", {name: /Try on/})).toBeNull()
    fireEvent.click(screen.getByRole("button", {name: /Season ends/}))
    discover.mockReturnValueOnce(false)
    fireEvent.click(button("Try on Season 4 pin"))
    expect(useScreen.getState().popovers.season).toBe(true)
    discover.mockImplementationOnce(() => {
        useScreen.getState().closeAll()
        return true
    })
    fireEvent.click(button("Try on Season 4 pin"))
    expect(discover).toHaveBeenLastCalledWith("badge.season-4", "season")
    expect(useScreen.getState().popovers.season).toBe(false)
})
