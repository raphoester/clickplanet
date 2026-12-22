// @vitest-environment jsdom
import {act, cleanup, fireEvent, render, screen} from "@testing-library/react"
import {afterEach, expect, it, vi} from "vitest"
import type {ChatMessage} from "../../../backends/chat.ts"
import {NameColor} from "../../../backends/player.ts"
import {useBadges} from "../../badges/badgesStore.ts"
import ChatLog from "../../chat/ChatLog.tsx"
import {useNameplates} from "../../nameplates/nameplatesStore.ts"
import {usePlayerCard} from "../../players/playerCardStore.ts"
import PlayersPanel from "../../players/PlayersPanel.tsx"
import {useRoster} from "../../players/rosterStore.ts"
import {cosmeticSets} from "../cosmeticSets.ts"
import {useWorn, WORN_BATCH_MS} from "../wornStore.ts"

const ana = {accountId: "a", key: "first", name: "آنا", color: NameColor.TEAL, guest: false, admin: true, countryCode: "fr"}
const guest = {...ana, accountId: "g", key: "guest", name: "guest_abc", guest: true, admin: false}
const message: ChatMessage = {
    id: "1", sentAt: 100, countryCode: "fr", authorAccountId: ana.accountId, text: "hello", reactions: [], reactionsVersion: 0,
}

afterEach(() => {
    cleanup()
    useWorn.getState().serve()
    useNameplates.getState().serve(undefined)
    useBadges.getState().serve(undefined)
    useRoster.getState().lose()
    usePlayerCard.getState().close()
    vi.useRealTimers()
})

it("shares one late appearance read across chat groups and the roster, skipping guests and deleted authors", async () => {
    vi.useFakeTimers()
    const getWornCosmetics = vi.fn(async () => new Map([[ana.accountId, {nameplate: "nameplate.pl"}]]))
    useWorn.getState().serve({getWornCosmetics})
    useNameplates.getState().learn([ana, guest])
    useNameplates.setState(({nameplates}) => ({nameplates: {...nameplates, gone: null}}))
    useRoster.setState({state: {kind: "ready", entries: [ana, guest]}})
    const {container} = render(<>
        <ChatLog loading={false} messages={[
            message, {...message, id: "2"}, {...message, id: "3", authorAccountId: guest.accountId},
            {...message, id: "4", authorAccountId: "gone"}, {...message, id: "5"},
        ]}/>
        <PlayersPanel/>
    </>)
    const buttons = screen.getAllByRole("button", {name: ana.name})
    expect(buttons).toHaveLength(3)
    const names = buttons.map(button => button.querySelector("bdi")!.firstChild)
    expect(container.querySelector(".cosmetic-trim")).toBeNull()
    await act(async () => { await vi.advanceTimersByTimeAsync(WORN_BATCH_MS) })
    expect(getWornCosmetics.mock.calls).toEqual([[[ana.accountId]]])
    expect(container.querySelectorAll(".cosmetic-trim")).toHaveLength(3)
    buttons.forEach((button, index) => expect(button.querySelector("bdi")?.firstChild).toBe(names[index]))
    for (const button of buttons) {
        expect(button.querySelector(".cosmetic-trim.cosmetic-pl")).not.toBeNull()
        expect(button.querySelector("bdi")?.textContent).toBe(ana.name)
    }

    act(() => useWorn.getState().learn(ana.accountId, {frame: "frame.orbit", nameplate: "nameplate.solar"}))
    expect(container.querySelectorAll(".cosmetic-trim.cosmetic-orbit")).toHaveLength(3)
    act(() => useWorn.getState().learn(ana.accountId, {frame: "frame.unknown"}))
    expect(container.querySelector(".social-name")).toBeNull()
    expect(screen.getAllByRole("button", {name: ana.name})).toEqual(buttons)
})

it.each(Object.values(cosmeticSets))("keeps the profile buttons and badges when wearing $frame.id", ({frame, finish}) => {
    useNameplates.getState().learn([ana])
    useRoster.setState({state: {kind: "ready", entries: [ana]}})
    useBadges.setState({badges: {a: {streak: 17, wornTitle: {id: "og", name: "OG"}}}})
    useWorn.getState().learn(ana.accountId, {frame: frame.id})
    render(<>
        <ChatLog loading={false} messages={[message]}/>
        <PlayersPanel/>
    </>)
    for (const name of ["Admin", "OG", "17-day streak"]) expect(screen.getAllByRole("img", {name})).toHaveLength(2)
    const buttons = screen.getAllByRole("button", {name: ana.name})
    expect(buttons).toHaveLength(2)
    for (const button of buttons) {
        expect(button.title).toBe(ana.name)
        const trim = button.querySelector(`.cosmetic-${finish}[aria-hidden=true]`)!
        expect(trim.querySelectorAll("svg.cosmetic-end")).toHaveLength(2)
        expect(trim.querySelector("svg.cosmetic-finial")).not.toBeNull()
        fireEvent.click(button)
        expect(usePlayerCard.getState().player).toMatchObject({accountId: ana.accountId, name: ana.name, color: ana.color})
        usePlayerCard.getState().close()
    }
    act(() => useWorn.getState().learn(ana.accountId, {}))
    for (const button of buttons) expect(button.textContent).toBe(ana.name)
    expect(document.querySelector(".social-name")).toBeNull()
})
