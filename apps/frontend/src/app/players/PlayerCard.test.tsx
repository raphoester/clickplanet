// @vitest-environment jsdom
import {afterEach, describe, expect, it, vi} from "vitest"
import {act, cleanup, render, screen, within} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {NameColor, PlayerInfo, PlayerInfoBackend, PlayerLine} from "../../backends/player.ts"
import {useBadges} from "../badges/badgesStore.ts"
import {useRoster} from "./rosterStore.ts"
import PlayerCard from "./PlayerCard.tsx"

afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
    useBadges.getState().serve(undefined)
    useRoster.getState().lose()
})

const ana: PlayerLine = {accountId: "account-ana", name: "Ana", countryCode: "fr", guest: false, admin: false, color: NameColor.UNSPECIFIED}
const bo: PlayerLine = {accountId: "account-bo", name: "guest_Bo", countryCode: "de", guest: true, admin: false, color: NameColor.UNSPECIFIED}

const backendAnswering = (answer: (accountId: string) => Promise<PlayerInfo | undefined>) =>
    ({playerInfo: vi.fn(answer)}) satisfies PlayerInfoBackend

const stat = (label: string) => screen.getByText(label).nextElementSibling?.textContent

describe("PlayerCard", () => {
    it("shows who was clicked, and the player's stats once read", async () => {
        const backend = backendAnswering(async () => ({
            name: "Ana", guest: false, tilesTaken: 1234, streakCurrent: 1, streakBest: 7, freezesHeld: 0, frozenDays: [], createdAt: Date.UTC(2026, 8, 1, 12), admin: false, color: NameColor.UNSPECIFIED,
            titles: [], playsFor: [], pastNames: [], playsAgainst: [],
        }))
        render(<PlayerCard player={ana} backend={backend} onClose={() => {}}/>)

        const dialog = screen.getByRole("dialog", {name: "Ana"})
        expect(within(dialog).getByRole("img", {name: "France"})).toBeDefined()
        expect(dialog.textContent).not.toContain("#")
        expect(within(dialog).getByRole("status").textContent).toBe("Loading…")

        await screen.findByText("Tiles taken")
        expect(stat("Tiles taken")).toBe((1234).toLocaleString())
        expect(stat("Streak")).toBe("1 day")
        expect(stat("Best streak")).toBe("7 days")
        expect(stat("Playing since")).toBe(new Intl.DateTimeFormat(undefined, {dateStyle: "medium"}).format(Date.UTC(2026, 8, 1, 12)))
        expect(backend.playerInfo).toHaveBeenCalledWith("account-ana")
    })

    it("shows the player's level beside the name, and none when the server keeps none", async () => {
        const info = {name: "Ana", guest: false, tilesTaken: 0, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: []}
        const view = render(<PlayerCard player={ana}
                                        backend={backendAnswering(async () => ({...info, level: {level: 12, xp: 20_000, levelXp: 18_634, nextLevelXp: 24_192}}))}
                                        onClose={() => {}}/>)

        expect(await screen.findByRole("img", {name: "Level 12"})).toBeDefined()
        view.unmount()

        render(<PlayerCard player={ana} backend={backendAnswering(async () => info)} onClose={() => {}}/>)
        await screen.findByText("Tiles taken")
        expect(screen.queryByRole("img", {name: /Level/})).toBeNull()
    })

    it("leaves out a creation date the server does not know", async () => {
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({name: "Ana", guest: false, tilesTaken: 0, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: []}))}
                           onClose={() => {}}/>)

        await screen.findByText("Tiles taken")
        expect(screen.queryByText("Playing since")).toBeNull()
    })

    it("shows the day the player last took a tile, and nothing when it took none", async () => {
        vi.useFakeTimers({toFake: ["Date"], now: Date.UTC(2026, 11, 1, 9)})
        const info = {name: "Ana", guest: false, tilesTaken: 3, streakCurrent: 0, streakBest: 1, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: []}
        const answering = async (lastPlayedDay: string | undefined) => {
            const view = render(<PlayerCard player={ana} backend={backendAnswering(async () => ({...info, lastPlayedDay}))} onClose={() => {}}/>)
            await screen.findByText("Tiles taken")
            const shown = screen.queryByTitle("Last active")?.getAttribute("aria-label")
            view.unmount()
            return shown
        }

        expect(await answering("2026-12-01")).toBe("Last active: Today")
        expect(await answering("2026-11-30")).toBe("Last active: Yesterday")
        expect(await answering("2026-11-18")).toBe("Last active: 13 days ago")
        expect(await answering(undefined)).toBeUndefined()
        vi.useRealTimers()
    })

    it("shows when a page of the player was last open, to the minute, over the day it last took a tile", async () => {
        const now = Date.UTC(2026, 11, 1, 9)
        vi.useFakeTimers({toFake: ["Date"], now})
        const info = {name: "Ana", guest: false, tilesTaken: 3, streakCurrent: 0, streakBest: 1, freezesHeld: 0, frozenDays: [], lastPlayedDay: "2026-11-18", admin: false, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: []}
        const seen = async (lastSeenAt: number) => {
            const view = render(<PlayerCard player={ana} backend={backendAnswering(async () => ({...info, lastSeenAt}))} onClose={() => {}}/>)
            await screen.findByText("Tiles taken")
            const shown = screen.queryByTitle("Last active")?.getAttribute("aria-label")
            view.unmount()
            return shown
        }

        expect(await seen(now - 20_000)).toBe("Last active: Just now")
        expect(await seen(now - 5 * 60_000)).toBe("Last active: 5 min. ago")
        expect(await seen(now - 3 * 3_600_000 - 59 * 60_000)).toBe("Last active: 3 hr. ago")
        expect(await seen(now - 30 * 3_600_000)).toBe("Last active: Yesterday")
        expect(await seen(now - 4 * 86_400_000)).toBe("Last active: 4 days ago")
        vi.useRealTimers()
    })

    it("immediately changes the emblem on a card opened from an earlier message", () => {
        const announce = (countryCode: string) => act(() => {
            useRoster.getState().hear({kind: "entry", entry: {...bo, key: "2", countryCode}})
        })
        useRoster.getState().hear({kind: "roster", entries: [{...bo, key: "2"}]})
        render(<PlayerCard player={bo} backend={backendAnswering(vi.fn())} onClose={() => {}}/>)
        expect(screen.getByRole("img", {name: "Germany"})).toBeDefined()
        announce("void")
        expect(screen.getByRole("img", {name: "Void"}).querySelector(".country-flag--void")).not.toBeNull()
        expect(screen.queryByRole("img", {name: "Germany"})).toBeNull()
        announce("de")
        expect(screen.getByRole("img", {name: "Germany"})).toBeDefined()
    })

    it("says the player is online while it is on the roster, in place of the day it was last active", async () => {
        useRoster.getState().hear({kind: "roster", entries: [{...ana, key: "1"}]})
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({name: "Ana", guest: false, tilesTaken: 3, streakCurrent: 1, streakBest: 1, freezesHeld: 0, frozenDays: [], lastPlayedDay: "2026-11-02", admin: false, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: []}))}
                           onClose={() => {}}/>)

        await screen.findByText("Tiles taken")
        expect(screen.getByText("Online")).toBeDefined()
        expect(screen.queryByTitle("Last active")).toBeNull()
    })

    it("says the player is online over when it was last seen", async () => {
        useRoster.getState().hear({kind: "roster", entries: [{...ana, key: "1"}]})
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({name: "Ana", guest: false, tilesTaken: 3, streakCurrent: 1, streakBest: 1, freezesHeld: 0, frozenDays: [], lastSeenAt: Date.now() - 600_000, admin: false, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: []}))}
                           onClose={() => {}}/>)

        await screen.findByText("Tiles taken")
        expect(screen.getByText("Online")).toBeDefined()
        expect(screen.queryByTitle("Last active")).toBeNull()
    })

    it("wears the worn title on a banner and in the card's frame, with a medal for each title shown", async () => {
        const warlord = {id: "warlord", name: "Warlord", rank: {trackId: "conquest", trackName: "Conquest", number: 3, count: 5}}
        const devoted = {id: "devoted", name: "Devoted", rank: {trackId: "devotion", trackName: "Devotion", number: 2, count: 3}}
        useBadges.setState({badges: {"account-ana": {streak: 0, wornTitle: warlord}}})
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({
                               name: "Ana", guest: false, tilesTaken: 12_000, streakCurrent: 0, streakBest: 30, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED,
                               titles: [{id: "og", name: "OG"}, warlord, devoted], playsFor: [], pastNames: [], playsAgainst: [],
                               wornTitle: warlord,
                           }))}
                           onClose={() => {}}/>)

        const titles = await screen.findByRole("list", {name: "Titles"})
        expect(within(titles).getAllByRole("listitem").map((item) => item.querySelector(".player-card-held-name")?.textContent))
            .toEqual(["OG", "Warlord", "Devoted"])
        expect(screen.getByText("Rank 3 of 5 · Conquest")).toBeDefined()
        expect(document.querySelector(".player-card.title-frame-gold")).not.toBeNull()
    })

    it("shows one title bubble at a time on hover or tap", async () => {
        const user = userEvent.setup()
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({
                               name: "Ana", guest: false, tilesTaken: 1_000, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED,
                               titles: [
                                   {id: "halloween_2026", name: "Halloween 2026", feat: "Played on Halloween 2026"},
                                   {id: "raider", name: "Raider", rank: {trackId: "conquest", trackName: "Conquest", number: 2, count: 5}, feat: "Took 1,000 tiles"},
                                   {id: "new_title", name: "New title"},
                               ],
                               playsFor: [], pastNames: [], playsAgainst: [],
                           }))}
                           onClose={() => {}}/>)

        const raider = await screen.findByRole("button", {name: /Raider/, description: "Took 1,000 tiles"})
        const halloween = screen.getByRole("button", {name: /Halloween 2026/})
        expect(screen.queryByRole("status")).toBeNull()

        await user.hover(raider)
        expect(screen.getByRole("status").textContent).toBe("Took 1,000 tiles")
        await user.unhover(raider)
        expect(screen.queryByRole("status")).toBeNull()

        await user.pointer({keys: "[TouchA]", target: halloween})
        expect(screen.getByRole("status").textContent).toBe("Played on Halloween 2026")
        await user.pointer({keys: "[TouchA]", target: raider})
        expect(screen.getByRole("status").textContent).toBe("Took 1,000 tiles")
        await user.pointer({keys: "[TouchA]", target: raider})
        expect(screen.queryByRole("status")).toBeNull()

        await user.click(raider)
        await user.hover(halloween)
        expect(screen.getByRole("status").textContent).toBe("Played on Halloween 2026")
        await user.unhover(halloween)
        expect(screen.queryByRole("status")).toBeNull()

        expect(screen.queryByRole("button", {name: /New title/})).toBeNull()
    })

    it("reads the player's badge as it opens, and wears the title it says", async () => {
        const warlord = {id: "warlord", name: "Warlord", rank: {trackId: "conquest", trackName: "Conquest", number: 3, count: 5}}
        const badges = vi.fn(async (ids: readonly string[]) => ids.map((accountId) => ({accountId, streak: 0, wornTitle: warlord})))
        useBadges.getState().serve({badges})
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({
                               name: "Ana", guest: false, tilesTaken: 12_000, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED,
                               titles: [warlord], playsFor: [], pastNames: [], playsAgainst: [],
                           }))}
                           onClose={() => {}}/>)

        expect(await screen.findByText("Rank 3 of 5 · Conquest")).toBeDefined()
        expect(badges).toHaveBeenCalledWith(["account-ana"])
        expect(document.querySelector(".player-card.title-frame-gold")).not.toBeNull()
    })

    it("stamps OG beside the name of a player who holds it", async () => {
        useBadges.setState({badges: {"account-ana": {streak: 0, wornTitle: {id: "og", name: "OG"}}}})
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({
                               name: "Ana", guest: false, tilesTaken: 0, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED,
                               titles: [{id: "og", name: "OG"}], playsFor: [], pastNames: [], playsAgainst: [],
                               wornTitle: {id: "og", name: "OG"},
                           }))}
                           onClose={() => {}}/>)

        const dialog = screen.getByRole("dialog")
        expect(await within(dialog).findByRole("img", {name: "OG"})).toBeDefined()
        expect(document.querySelector(".player-card.title-frame-holo")).not.toBeNull()
    })

    it("draws no frame and no stamp for a player with no title", async () => {
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({name: "Ana", guest: false, tilesTaken: 3, streakCurrent: 1, streakBest: 1, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: []}))}
                           onClose={() => {}}/>)

        await screen.findByText("Tiles taken")
        expect(screen.queryByRole("img", {name: "OG"})).toBeNull()
        expect(document.querySelector("[class*='title-frame-']")).toBeNull()
    })

    it("shows no list for a player with no title", async () => {
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({name: "Ana", guest: false, tilesTaken: 3, streakCurrent: 1, streakBest: 1, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: []}))}
                           onClose={() => {}}/>)

        await screen.findByText("Tiles taken")
        expect(screen.queryByRole("list", {name: "Titles"})).toBeNull()
    })

    it("asks nothing for a guest, and shows only its flag", () => {
        const backend = backendAnswering(async () => undefined)
        render(<PlayerCard player={bo} backend={backend} onClose={() => {}}/>)

        const dialog = screen.getByRole("dialog", {name: "guest_Bo"})
        expect(within(dialog).getByRole("img", {name: "Germany"})).toBeDefined()
        expect(dialog.querySelector(".player-card-note")).toBeNull()
        expect(backend.playerInfo).not.toHaveBeenCalled()
    })

    it("shows a guest the title plate locked, and no stats it does not have", () => {
        render(<PlayerCard player={bo} backend={backendAnswering(async () => undefined)} onClose={() => {}}/>)

        const dialog = screen.getByRole("dialog", {name: "guest_Bo"})
        expect(within(dialog).getByText("Guest")).toBeDefined()
        expect(dialog.querySelectorAll(".title-emblem-locked").length).toBeGreaterThan(0)
        expect(within(dialog).queryByText("Tiles taken")).toBeNull()
    })

    it("ends a guest's own card on the sign-in door, in place of a report", async () => {
        const onSignIn = vi.fn()
        render(<PlayerCard player={bo} backend={backendAnswering(async () => undefined)} onSignIn={onSignIn} onClose={() => {}}/>)

        await userEvent.click(screen.getByRole("button", {name: "Sign in"}))
        expect(onSignIn).toHaveBeenCalledOnce()
        expect(screen.queryByRole("button", {name: "Report"})).toBeNull()
    })

    it("offers no sign-in on a signed player's card", async () => {
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({name: "Ana", guest: false, tilesTaken: 3, streakCurrent: 1, streakBest: 1, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: []}))}
                           onSignIn={() => {}}
                           onClose={() => {}}/>)

        await screen.findByText("Tiles taken")
        expect(screen.queryByRole("button", {name: "Sign in"})).toBeNull()
    })

    it("says so when the account has no card any more", async () => {
        render(<PlayerCard player={ana} backend={backendAnswering(async () => undefined)} onClose={() => {}}/>)

        expect(await screen.findByText("This player is gone.")).toBeDefined()
    })

    it("asks nothing for a player with no account id, and says it is gone", () => {
        const backend = backendAnswering(async () => undefined)
        render(<PlayerCard player={{...ana, accountId: "", name: "[deleted]"}} backend={backend} onClose={() => {}}/>)

        expect(screen.getByText("This player is gone.")).toBeDefined()
        expect(backend.playerInfo).not.toHaveBeenCalled()
    })

    it("reads the card again when it is given another account under the same name", async () => {
        const backend = backendAnswering(async (accountId: string) => ({
            name: "Ana", guest: false, tilesTaken: accountId === "account-ana" ? 1 : 2, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: false,
            color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: [],
        }))
        const {rerender} = render(<PlayerCard player={ana} backend={backend} onClose={() => {}}/>)
        await screen.findByText("Tiles taken")

        rerender(<PlayerCard player={{...ana, accountId: "account-other"}} backend={backend} onClose={() => {}}/>)

        await vi.waitFor(() => expect(backend.playerInfo).toHaveBeenLastCalledWith("account-other"))
        expect(backend.playerInfo).toHaveBeenCalledTimes(2)
    })

    it("says so when the stats cannot be read", async () => {
        vi.spyOn(console, "error").mockImplementation(() => {})
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => Promise.reject(new Error("down")))}
                           onClose={() => {}}/>)

        expect(await screen.findByText("The stats could not be loaded.")).toBeDefined()
    })

    it("shows the names the player went by before, newest first", async () => {
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({
                               name: "Ana", guest: false, tilesTaken: 0, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED,
                               titles: [], playsFor: [], playsAgainst: [],
                               pastNames: [{name: "BraveFox42", leftAt: Date.UTC(2026, 10, 12)}, {name: "Ana_L", leftAt: Date.UTC(2026, 10, 1)}],
                           }))}
                           onClose={() => {}}/>)

        const line = await screen.findByText(/^Previously known as/)
        expect(line.textContent).toBe("Previously known as BraveFox42, Ana_L")
    })

    it("says nothing of past names for a player that never changed its own", async () => {
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({name: "Ana", guest: false, tilesTaken: 0, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], playsAgainst: [], pastNames: []}))}
                           onClose={() => {}}/>)

        await screen.findByText("Tiles taken")
        expect(screen.queryByText(/Previously known as/)).toBeNull()
    })

    it("shows the countries the server says a player fought for and against, most tiles first", async () => {
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({
                               name: "Ana", guest: false, tilesTaken: 1300, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED, titles: [],
                               playsFor: [{countryCode: "fr", tiles: 1200}, {countryCode: "be", tiles: 100}],
                               pastNames: [], playsAgainst: [{countryCode: "de", tiles: 500}, {countryCode: "es", tiles: 300}, {countryCode: "it", tiles: 150}],
                           }))}
                           onClose={() => {}}/>)

        const foughtFor = await screen.findByRole("region", {name: "Fought for"})
        const foughtAgainst = screen.getByRole("region", {name: "Fought against"})
        const rows = (front: HTMLElement) => within(front).getAllByRole("listitem").map((row) => row.textContent)
        expect(rows(foughtFor)).toEqual([`France${(1200).toLocaleString()}`, "Belgium100"])
        expect(rows(foughtAgainst)).toEqual(["Germany500", "Spain300", "Italy150"])
        expect(screen.queryByRole("button", {name: /See all/})).toBeNull()
    })

    it("leaves out a side the player has no tiles on, and the whole part with none", async () => {
        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({
                               name: "Ana", guest: false, tilesTaken: 4, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED, titles: [],
                               playsFor: [{countryCode: "fr", tiles: 4}], pastNames: [], playsAgainst: [],
                           }))}
                           onClose={() => {}}/>)

        expect(await screen.findByRole("region", {name: "Fought for"})).toBeDefined()
        expect(screen.queryByRole("region", {name: "Fought against"})).toBeNull()
        cleanup()

        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({name: "Ana", guest: false, tilesTaken: 0, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: false, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: []}))}
                           onClose={() => {}}/>)

        await screen.findByText("Tiles taken")
        expect(screen.queryByRole("region", {name: "Fought for"})).toBeNull()
    })

    it("crowns an admin in its title, as clicked or as read", async () => {
        render(<PlayerCard player={{...ana, admin: true}}
                           backend={backendAnswering(async () => undefined)}
                           onClose={() => {}}/>)
        expect(within(screen.getByRole("dialog")).getByRole("img", {name: "Admin"})).toBeDefined()
        cleanup()

        render(<PlayerCard player={ana}
                           backend={backendAnswering(async () => ({name: "Ana", guest: false, tilesTaken: 0, streakCurrent: 0, streakBest: 0, freezesHeld: 0, frozenDays: [], admin: true, color: NameColor.UNSPECIFIED, titles: [], playsFor: [], pastNames: [], playsAgainst: []}))}
                           onClose={() => {}}/>)
        expect(screen.queryByRole("img", {name: "Admin"})).toBeNull()
        expect(await screen.findByRole("img", {name: "Admin"})).toBeDefined()
    })

    describe("a report", () => {
        const guestCard = () => backendAnswering(async () => undefined)

        it("is not offered with no reporter wired", () => {
            render(<PlayerCard player={bo} backend={guestCard()} onClose={() => {}}/>)

            expect(screen.queryByRole("button", {name: "Report"})).toBeNull()
        })

        it("is not offered for a player line with no account", () => {
            render(<PlayerCard player={{...bo, accountId: ""}} backend={guestCard()} reporter={{reportPlayer: vi.fn()}}
                               onClose={() => {}}/>)

            expect(screen.queryByRole("button", {name: "Report"})).toBeNull()
        })

        it("opens in place of the card, and sends the account on the card with no message", async () => {
            const reporter = {reportPlayer: vi.fn(async () => undefined)}
            render(<PlayerCard player={bo} backend={guestCard()} reporter={reporter} onClose={() => {}}/>)
            const user = userEvent.setup()

            await user.click(screen.getByRole("button", {name: "Report"}))

            expect(screen.getAllByRole("dialog")).toHaveLength(1)
            expect(screen.getByRole("dialog", {name: "Report guest_Bo"})).not.toBeNull()

            await user.click(screen.getByRole("radio", {name: "Abuse in the chat"}))
            await user.click(screen.getByRole("button", {name: "Send"}))

            expect(reporter.reportPlayer).toHaveBeenCalledWith(
                {accountId: "account-bo", reason: "chat-abuse", text: ""})
        })

        it("steps back to the card when the report is closed", async () => {
            const onClose = vi.fn()
            render(<PlayerCard player={bo} backend={guestCard()} reporter={{reportPlayer: vi.fn()}} onClose={onClose}/>)
            const user = userEvent.setup()

            await user.click(screen.getByRole("button", {name: "Report"}))
            await user.keyboard("{Escape}")

            expect(screen.getByRole("dialog", {name: "guest_Bo"})).not.toBeNull()
            expect(onClose).not.toHaveBeenCalled()
        })
    })
})
