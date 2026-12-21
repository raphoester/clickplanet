// @vitest-environment jsdom
import {textBody} from "../chat/said.ts"
import {Duration, Timestamp} from "@bufbuild/protobuf"
import {Code} from "@connectrpc/connect"
import {act, cleanup, fireEvent, render, screen, waitFor, within} from "@testing-library/react"
import {StrictMode, useState} from "react"
import {afterEach, describe, expect, it, onTestFinished, vi} from "vitest"
import {AROUND} from "../chat/theirConversations.ts"
import {timeOf} from "../components/time.ts"
import {ACCOUNT, AT, FakeAdmin} from "../fakeAdmin.ts"
import {GetDecisionResponse} from "../gen/grpc/arbitration/v1/admin_pb.ts"
import {AdminGetPlayerResponse, FormerName} from "../gen/grpc/player/v1/admin_pb.ts"
import {GetMuteResponse, KeptMessage} from "../gen/grpc/chat/v1/admin_pb.ts"
import {MuteKind} from "../gen/grpc/chat/v1/chat_pb.ts"
import {
    BanCause, BanChange, BanEntry, InspectPlayerResponse, JuryVerdict, OperatorAct, WarnPlayerResponse, WatchdogReading,
} from "../gen/grpc/antibot/v1/admin_pb.ts"
import {RevertState} from "../gen/grpc/planet/v1/admin_pb.ts"
import {Player as Identity} from "../gen/grpc/player/v1/player_pb.ts"
import {AdminGetProgressResponse} from "../gen/grpc/progression/v1/admin_pb.ts"
import {CountryTiles, Stats} from "../gen/grpc/progression/v1/progression_pb.ts"
import {Opened} from "../navigation.ts"
import {ALERTS_OFF, ANTIBOT_OFF, NO_USERNAME, NOT_ENFORCED} from "./actions.ts"
import {REVERT_READ_MS} from "./useReverts.ts"
import {PlayersPage} from "./PlayersPage.tsx"
import {NO_PROFILE} from "./ProfilePanel.tsx"

afterEach(cleanup)

function Page({admin, first}: {admin: FakeAdmin, first?: Opened}) {
    const [opened, setOpened] = useState(first)
    return <PlayersPage opened={opened} onOpen={setOpened} clients={admin.clients()}/>
}

function said(n: number, accountId = ACCOUNT, authorName = "BraveFox42") {
    return new KeptMessage({
        messageId: `${accountId}-${n}`, accountId, authorName, body: textBody(`${authorName} ${n}`),
        sentAt: Timestamp.fromDate(new Date(AT.getTime() + n * 60_000)), countryId: "fr",
    })
}

function tool(name: string) {
    fireEvent.click(screen.getByRole("tab", {name}))
}

function controlPolling() {
    vi.useFakeTimers({toFake: ["Date", "setTimeout", "clearTimeout"]})
    onTestFinished(() => { vi.useRealTimers() })
    return (ms = REVERT_READ_MS) => act(() => vi.advanceTimersByTimeAsync(ms))
}

function confirm(label: string, yes: string) {
    fireEvent.click(screen.getByRole("button", {name: label}))
    fireEvent.click(screen.getByRole("button", {name: yes}))
}

// The rows of the list, its head left out.
function rows(): HTMLElement[] {
    return screen.getAllByRole("row").slice(1)
}

function search(typed: string) {
    fireEvent.change(screen.getByRole("searchbox", {name: "Name, account id or address"}), {target: {value: typed}})
}

describe("the player list", () => {
    it("shows the top players first, each by its flag and its name rather than its account id", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin}/>)

        expect(await screen.findByText("2 of 75 players")).toBeTruthy()
        const [named, anonymous] = rows()
        expect(within(named).getByText("BraveFox42")).toBeTruthy()
        expect(within(named).getByText("\u{1F1EB}\u{1F1F7}")).toBeTruthy()
        expect(within(named).getByText("France")).toBeTruthy()
        expect(screen.queryByText(ACCOUNT)).toBeNull()
        expect(within(anonymous).getByText("No account")).toBeTruthy()
        expect(within(anonymous).getByText("2001:db8:1:2::/64")).toBeTruthy()
        expect(admin.askedFor("topPlayers")).toEqual([{limit: 20}])
        expect(admin.askedFor("getPlayers")).toEqual([{accountIds: [ACCOUNT]}])
    })

    it("sorts the rows read by a column, most first, then least first", async () => {
        render(<Page admin={new FakeAdmin()}/>)

        await screen.findByText("2 of 75 players")
        fireEvent.click(screen.getByRole("button", {name: "Held"}))
        expect(within(rows()[0]).getByText("No account")).toBeTruthy()
        expect(screen.getByRole("columnheader", {name: "Held ▾"}).getAttribute("aria-sort")).toBe("descending")
        fireEvent.click(screen.getByRole("button", {name: "Held ▾"}))
        expect(within(rows()[0]).getByText("BraveFox42")).toBeTruthy()
    })

    it("still lists the players when their names cannot be read, and says why", async () => {
        const admin = new FakeAdmin()
        admin.refuse("getPlayers", Code.Unavailable)
        render(<Page admin={admin}/>)

        expect(await screen.findByText("The names could not be read. The call failed: refused")).toBeTruthy()
        expect(within(rows()[0]).getByText("Unnamed")).toBeTruthy()
    })

    it("finds who painted a flag on a country's ground, and goes back to the most active", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin}/>)

        await screen.findByText("2 of 75 players")
        fireEvent.change(screen.getByRole("textbox", {name: "Flag"}), {target: {value: "PS"}})
        fireEvent.change(screen.getByRole("textbox", {name: "On the ground of"}), {target: {value: "il"}})
        expect(screen.getByText("Palestinian Territories")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", {name: "Filter"}))

        expect(await screen.findByText("2 players")).toBeTruthy()
        expect(screen.getByRole("heading", {name: "Took tiles for Palestinian Territories on Israel's ground"})).toBeTruthy()
        expect(admin.askedFor("findPlayers")).toEqual([{flagCountryId: "ps", areaCountryId: "il", limit: 20}])
        fireEvent.click(screen.getByRole("button", {name: "× Back to the most active"}))
        expect(await screen.findByText("2 of 75 players")).toBeTruthy()
    })

    it("finds any account by a part of its name, and opens it", async () => {
        const admin = new FakeAdmin()
        admin.identities.push(new Identity({accountId: "5e0c1b2a-3d4e-4f60-8a71-9b2c3d4e5f60", name: "guest_a1b2c3", guest: true}))
        render(<Page admin={admin}/>)

        await screen.findByText("2 of 75 players")
        expect((screen.getByRole("button", {name: "Find"}) as HTMLButtonElement).disabled).toBe(true)
        search(" GUEST_A1 ")
        fireEvent.click(screen.getByRole("button", {name: "Find"}))
        expect(await screen.findByText("1 account")).toBeTruthy()
        expect(within(rows()[0]).getByText("guest code")).toBeTruthy()
        expect(admin.askedFor("searchPlayers")).toEqual([{name: "GUEST_A1", limit: 20}])

        search("brave")
        fireEvent.click(screen.getByRole("button", {name: "Find"}))
        const row = within(await screen.findByRole("row", {name: /BraveFox42/}))
        expect(row.getByText("username")).toBeTruthy()
        fireEvent.click(row.getByRole("button", {name: "BraveFox42"}))
        expect(await screen.findByRole("heading", {name: "BraveFox42 France"})).toBeTruthy()
        expect(admin.askedFor("inspectPlayer")).toEqual([{accountId: ACCOUNT}])
    })

    it("says when no name holds what was typed", async () => {
        render(<Page admin={new FakeAdmin()}/>)

        search("nobody")
        fireEvent.click(screen.getByRole("button", {name: "Find"}))
        expect(await screen.findByText("No account has a name holding “nobody”.")).toBeTruthy()
    })

    it("says when a name search fails, and tries again", async () => {
        const admin = new FakeAdmin()
        admin.refuse("searchPlayers", Code.Unavailable)
        render(<Page admin={admin}/>)

        await screen.findByText("2 of 75 players")
        search("brave")
        fireEvent.click(screen.getByRole("button", {name: "Find"}))
        fireEvent.click(await screen.findByRole("button", {name: "Try again"}))
        expect(admin.askedFor("searchPlayers")).toHaveLength(2)
    })

    it("opens a row by its account, and its address from there", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin}/>)

        await screen.findByText("2 of 75 players")
        fireEvent.click(within(rows()[0]).getByRole("button", {name: "BraveFox42 France"}))
        expect(await screen.findByText(/^0 of 0$/)).toBeTruthy()
        expect(screen.getByRole("heading", {name: "BraveFox42 France"})).toBeTruthy()
        expect(admin.askedFor("inspectPlayer")).toEqual([{accountId: ACCOUNT}])

        const card = screen.getByRole("article")
        fireEvent.click(within(card).getByRole("button", {name: "Open"}))
        expect(await screen.findByRole("heading", {name: "203.0.113.7"})).toBeTruthy()
        await screen.findByText(/^0 of 0$/)
        expect(admin.askedFor("inspectPlayer")).toEqual([{accountId: ACCOUNT}, {scope: "203.0.113.7"}])
    })

    it("opens what the operator typed: an account id or an address", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin}/>)

        search(" 198.51.100.4 ")
        fireEvent.click(screen.getByRole("button", {name: "Open"}))
        await screen.findByText(/^0 of 0$/)
        expect(admin.askedFor("inspectPlayer")).toEqual([{scope: "198.51.100.4"}])
        expect(admin.askedFor("searchPlayers")).toEqual([])
    })
})

describe("one player", () => {
    const account: Opened = {caller: {accountId: ACCOUNT}, name: "BraveFox42"}
    const address: Opened = {caller: {scope: "203.0.113.7"}}

    it("reads what the game keeps about the account, under the name it holds now", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={{caller: {accountId: ACCOUNT}, name: "OldName"}}/>)

        const profile = await screen.findByRole("region", {name: "Profile"})
        expect(await within(profile).findByText(/^Signed in, made/)).toBeTruthy()
        expect(within(profile).getByText("(username)")).toBeTruthy()
        expect(within(profile).getByText("1200")).toBeTruthy()
        expect(within(profile).getByText("3 days now, best 12 days")).toBeTruthy()
        expect(within(profile).getByText("France")).toBeTruthy()
        expect(within(profile).getByText("United Kingdom")).toBeTruthy()
        expect(screen.getByRole("heading", {name: "BraveFox42 France"})).toBeTruthy()
        expect(admin.askedFor("getPlayer")).toEqual([{accountId: ACCOUNT}])
        expect(admin.askedFor("getProgress")).toEqual([{accountId: ACCOUNT}])
    })

    it("asks who the account is and how far it got at once", async () => {
        const admin = new FakeAdmin()
        const release = admin.hold("getPlayer")
        render(<Page admin={admin} first={account}/>)

        expect(admin.askedFor("getProgress")).toEqual([{accountId: ACCOUNT}])
        release()
        const profile = await screen.findByRole("region", {name: "Profile"})
        expect(await within(profile).findByText("1200")).toBeTruthy()
    })

    it("lists every name the account held before, newest first, and which an operator replaced", async () => {
        const admin = new FakeAdmin()
        const day = 24 * 3600 * 1000
        admin.profile = new AdminGetPlayerResponse({
            ...admin.profile,
            formerNames: [
                new FormerName({name: "Player42", untilUnixMs: BigInt(AT.getTime() - day)}),
                new FormerName({name: "Hitler88", untilUnixMs: BigInt(AT.getTime() - 9 * day), renamedByOperator: true}),
            ],
        })
        render(<Page admin={admin} first={account}/>)

        const profile = await screen.findByRole("region", {name: "Profile"})
        const names = within(await within(profile).findByRole("list")).getAllByRole("listitem").map(item => item.textContent)
        expect(names).toEqual([
            `Player42 until ${timeOf(new Date(AT.getTime() - day))}`,
            `Hitler88 until ${timeOf(new Date(AT.getTime() - 9 * day))}, renamed by an operator`,
        ])
    })

    it("says none for an account that never changed its name, and folds a long list behind All", async () => {
        const admin = new FakeAdmin()
        const view = render(<Page admin={admin} first={account}/>)
        const profile = await screen.findByRole("region", {name: "Profile"})
        expect((await within(profile).findByText("Former names")).nextElementSibling?.textContent).toBe("none")
        view.unmount()

        admin.profile = new AdminGetPlayerResponse({
            ...admin.profile,
            formerNames: Array.from({length: 7}, (_, i) => new FormerName({name: `Name_${i}`, untilUnixMs: BigInt(AT.getTime() - i * 1000)})),
        })
        render(<Page admin={admin} first={account}/>)
        const again = await screen.findByRole("region", {name: "Profile"})
        expect(within(await within(again).findByRole("list")).getAllByRole("listitem")).toHaveLength(5)

        fireEvent.click(within(again).getByRole("button", {name: "All 7"}))
        expect(within(within(again).getByRole("list")).getAllByRole("listitem")).toHaveLength(7)
    })

    it("folds the countries past five behind All", async () => {
        const admin = new FakeAdmin()
        admin.progress.playsAgainst = ["de", "es", "it", "pt", "be", "nl", "ch"]
            .map((countryId, i) => new CountryTiles({countryId, tiles: BigInt(70 - i)}))
        render(<Page admin={admin} first={account}/>)

        const profile = await screen.findByRole("region", {name: "Profile"})
        await within(profile).findByText("Germany")
        expect(within(profile).queryByText("Netherlands")).toBeNull()

        fireEvent.click(within(profile).getByRole("button", {name: "All 7"}))
        expect(within(profile).getByText("Switzerland")).toBeTruthy()
    })

    it("shows the progress of an account with no name and no guest code", async () => {
        const admin = new FakeAdmin()
        admin.refuse("getPlayer", Code.NotFound)
        render(<Page admin={admin} first={{caller: {accountId: ACCOUNT}}}/>)

        const profile = await screen.findByRole("region", {name: "Profile"})
        expect(await within(profile).findByText("none: it never joined the roster or posted, so it has no guest code")).toBeTruthy()
        expect(within(profile).getByText("1200")).toBeTruthy()
        expect(within(profile).queryByText("Account")).toBeNull()
        expect(screen.getByRole("heading", {name: "Unnamed France"})).toBeTruthy()
    })

    it("names none an account that never got a name or a guest code, and says what auth knows of it", async () => {
        const admin = new FakeAdmin()
        admin.profile = new AdminGetPlayerResponse({guest: true, createdAtUnixMs: BigInt(AT.getTime())})
        render(<Page admin={admin} first={{caller: {accountId: ACCOUNT}}}/>)

        const profile = await screen.findByRole("region", {name: "Profile"})
        expect(await within(profile).findByText("none: it never joined the roster or posted, so it has no guest code")).toBeTruthy()
        expect(within(profile).getByText("Account")).toBeTruthy()
        expect(within(profile).getByText("1200")).toBeTruthy()
    })

    it("says when the game keeps nothing about an account, and reads no profile for an address", async () => {
        const admin = new FakeAdmin()
        admin.refuse("getPlayer", Code.NotFound)
        admin.progress = new AdminGetProgressResponse({stats: new Stats()})
        render(<Page admin={admin} first={account}/>)
        expect(await screen.findByText(NO_PROFILE)).toBeTruthy()
        cleanup()

        render(<Page admin={admin} first={address}/>)
        await screen.findByText(/^0 of 0$/)
        expect(screen.queryByRole("region", {name: "Profile"})).toBeNull()
        expect(admin.askedFor("getPlayer")).toHaveLength(1)
        expect(admin.askedFor("getProgress")).toHaveLength(1)
    })

    it("shows what the account said in its conversations on asking, read by its account id, no one tagged", async () => {
        const admin = new FakeAdmin()
        admin.chat = [said(1, "account-cleo", "Cleo"), said(2), said(3, "account-dan", "Dan")]
        render(<Page admin={admin} first={account}/>)

        const messages = within(await screen.findByRole("region", {name: "Their messages"}))
        const fold = await messages.findByRole("button", {name: /^What BraveFox42 said/})
        expect(await messages.findByText("4 messages")).toBeTruthy()
        expect(admin.askedFor("listMessages")).toEqual([])
        fireEvent.click(fold)
        const list = await messages.findByRole("list", {name: "Their conversations, newest first"})
        const shown = within(list).getAllByRole("list", {name: "A conversation"}).map(conversation =>
            within(conversation).getAllByText(/^\w+ \d+$/, {selector: ".line-text"}).map(line => line.textContent))
        expect(shown).toEqual([["Cleo 1", "BraveFox42 2", "Dan 3"]])
        expect(messages.getByText("BraveFox42 2").closest("li")?.className).toContain("line-theirs")
        expect(messages.queryByText("reported")).toBeNull()
        expect(messages.queryByText("reporter")).toBeNull()
        expect(admin.askedFor("listMessages")).toEqual([
            {accountId: ACCOUNT, limit: 20},
            {beforeMessageId: `${ACCOUNT}-2`, limit: AROUND},
            {afterMessageId: `${ACCOUNT}-2`, limit: AROUND},
        ])
    })

    it("reads no messages for an address: the chat keeps them by account", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={address}/>)

        await screen.findByText(/^0 of 0$/)
        expect(screen.queryByRole("region", {name: "Their messages"})).toBeNull()
        expect(admin.askedFor("listMessages")).toEqual([])
    })

    it("says the antibot is off rather than failing", async () => {
        const admin = new FakeAdmin()
        admin.refuse("inspectPlayer", Code.Unimplemented)
        render(<Page admin={admin} first={account}/>)

        expect(await screen.findByText(ANTIBOT_OFF)).toBeTruthy()
    })

    it("bans, then reads the antibot again", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)
        await screen.findByText(/^42 in /)

        confirm("Ban", "Yes, ban")

        expect(await screen.findByText(/^Banned until .*, offence 2\.$/)).toBeTruthy()
        expect(admin.askedFor("banPlayer")).toEqual([{accountId: ACCOUNT, duration: undefined, reason: ""}])
        expect(admin.askedFor("inspectPlayer")).toHaveLength(2)
    })

    it("says at the top whether the player is banned, and shows a pardon only while one runs", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)
        await screen.findByText(/^42 in /)
        expect(screen.getByText("Not banned")).toBeTruthy()
        expect(screen.queryByText("Pardoned")).toBeNull()
        cleanup()

        admin.inspection = new InspectPlayerResponse({clicks: 42, banned: false, pardonedUntil: Timestamp.fromDate(AT)})
        render(<Page admin={admin} first={account}/>)
        expect(await screen.findByText("Pardoned")).toBeTruthy()
    })

    it("lifts the latest ban, and says when there is none", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={address}/>)

        tool("Unban")
        confirm("Unban", "Yes, unban")
        expect(await screen.findByText(/^Lifted offence 2: its ban was until .*\. Pardoned until .*\.$/)).toBeTruthy()
        expect(admin.askedFor("unbanPlayer")).toEqual([{scope: "203.0.113.7", reason: ""}])

        admin.refuse("unbanPlayer", Code.NotFound)
        confirm("Unban", "Yes, unban")
        expect(await screen.findByText("This player has no ban left to lift.")).toBeTruthy()
    })

    it("warns an account, reads the antibot again, and says when it was warned before", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)
        await screen.findByText(/^42 in /)
        expect(screen.queryByText(/^Warned /)).toBeNull()

        tool("Warn")
        admin.inspection = new InspectPlayerResponse({clicks: 42, banned: false, warnedAt: Timestamp.fromDate(AT)})
        confirm("Warn", "Yes, warn")

        expect(await screen.findByText(`Warned ${timeOf(AT)}.`)).toBeTruthy()
        expect(await screen.findByText(`Warned ${timeOf(AT)}, not confirmed yet`)).toBeTruthy()
        expect(admin.askedFor("warnPlayer")).toEqual([{accountId: ACCOUNT}])
        expect(admin.askedFor("inspectPlayer")).toHaveLength(2)

        const confirmed = new Date(AT.getTime() + 60_000)
        admin.warning = new WarnPlayerResponse({
            accountId: ACCOUNT, warnedAt: Timestamp.fromDate(AT), alreadyWarned: true, acknowledgedAt: Timestamp.fromDate(confirmed),
        })
        confirm("Warn", "Yes, warn")
        expect(await screen.findByText(`Already warned ${timeOf(AT)}, confirmed ${timeOf(confirmed)}. Nothing changed.`)).toBeTruthy()
    })

    it("says nobody is warned while the bans are not enforced, and offers no warning to an address", async () => {
        const admin = new FakeAdmin()
        admin.refuse("warnPlayer", Code.FailedPrecondition)
        render(<Page admin={admin} first={account}/>)

        tool("Warn")
        confirm("Warn", "Yes, warn")
        expect(await screen.findByText(NOT_ENFORCED)).toBeTruthy()
        cleanup()

        render(<Page admin={admin} first={address}/>)
        expect(screen.queryByRole("tab", {name: "Warn"})).toBeNull()
    })

    it("reverts only after a dry run, and asks with its numbers", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)

        tool("Revert")
        await screen.findByText("No revert yet.")
        const revert = () => screen.getByRole("button", {name: "Revert"}) as HTMLButtonElement
        expect(revert().disabled).toBe(true)

        fireEvent.click(screen.getByRole("button", {name: "Dry run"}))
        expect(await screen.findByText(/took 900 tiles this season and still holds 120\. Only those change, with the 40 shields it struck\./)).toBeTruthy()

        const release = admin.hold("revertPlayer")
        fireEvent.click(revert())
        expect(screen.getByText("Give back the 120 tiles BraveFox42 holds?")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", {name: "Yes, revert"}))
        expect(screen.getByRole("button", {name: "Dry run again"})).toHaveProperty("disabled", true)
        release()

        expect(await screen.findByText(/^Restored 118 of 120 tiles held\. The rest were retaken/)).toBeTruthy()
        expect(revert().disabled).toBe(true)
        expect(admin.askedFor("getReverts")).toHaveLength(3)
        expect(admin.askedFor("revertPlayer")).toEqual([
            {accountId: ACCOUNT, dryRun: true},
            {accountId: ACCOUNT, dryRun: false},
        ])
        await waitFor(() => expect(within(screen.getByRole("list", {name: "Past reverts"})).getAllByRole("listitem")
            .map(each => each.textContent)).toEqual([
            expect.stringContaining("Revert · DoneOperator900 tiles touched, 120 held, 118 given back, 40 shields"),
            expect.stringContaining("Dry run · DoneOperator900 tiles touched, 120 held, 40 shields"),
        ]))
    })

    it("shares one live history between progress and counts, even under StrictMode", async () => {
        const tick = controlPolling()
        const admin = new FakeAdmin()
        admin.revertEnd = RevertState.WAITING
        render(<StrictMode><Page admin={admin} first={address}/></StrictMode>)

        tool("Revert")
        await tick(0)
        const before = admin.askedFor("getReverts").length
        fireEvent.click(screen.getByRole("button", {name: "Dry run"}))
        await tick(0)
        expect(screen.getByText("Waits its turn…")).toBeTruthy()
        expect(screen.getByRole("button", {name: "Dry run"})).toHaveProperty("disabled", true)
        expect(screen.getByText("Dry run · Waits its turn")).toBeTruthy()

        admin.reverts[0].state = RevertState.RUNNING
        await tick()
        expect(screen.getByText("Reads the season's ledger…")).toBeTruthy()
        admin.reverts[0].state = RevertState.DONE
        await tick()
        expect(screen.getByText(/took 900 tiles in the last 72 hours and still holds 120/)).toBeTruthy()
        expect(screen.getByText("Dry run · Done")).toBeTruthy()
        await tick(5 * REVERT_READ_MS)
        expect(admin.askedFor("getReverts")).toHaveLength(before + 3)
    })

    it("retries a failed status read without submitting another request", async () => {
        const tick = controlPolling()
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)
        tool("Revert")
        await tick(0)

        vi.spyOn(admin, "getReverts").mockRejectedValueOnce(new Error("network down"))
        fireEvent.click(screen.getByRole("button", {name: "Dry run"}))
        await tick(0)
        expect(screen.getByText("network down")).toBeTruthy()
        expect(screen.getByRole("button", {name: "Dry run"})).toHaveProperty("disabled", true)

        await tick()
        expect(screen.getByText(/still holds 120/)).toBeTruthy()
        expect(admin.askedFor("revertPlayer")).toHaveLength(1)
    })

    it("checks history after losing a submission reply and retires the dry run", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)
        tool("Revert")
        await screen.findByText("No revert yet.")
        fireEvent.click(screen.getByRole("button", {name: "Dry run"}))
        await screen.findByText(/still holds 120/)

        admin.refuse("revertPlayer", Code.DeadlineExceeded)
        confirm("Revert", "Yes, revert")

        expect(await screen.findByText(/it may have done part/i)).toBeTruthy()
        expect(await screen.findByText("Revert · Done")).toBeTruthy()
        expect(screen.getByRole("button", {name: "Revert"})).toHaveProperty("disabled", true)
        expect(admin.askedFor("revertPlayer")).toHaveLength(2)
    })

    it("resumes a pending history on reopen without reusing its dry run or overlapping slow reads", async () => {
        const tick = controlPolling()
        const admin = new FakeAdmin()
        admin.revertEnd = RevertState.RUNNING
        render(<Page admin={admin} first={account}/>)
        tool("Revert")
        await tick(0)
        fireEvent.click(screen.getByRole("button", {name: "Dry run"}))
        await tick(0)
        tool("Ban")
        await tick(3 * REVERT_READ_MS)
        expect(admin.askedFor("getReverts")).toHaveLength(2)

        tool("Revert")
        await tick(0)
        expect(screen.getByRole("button", {name: "Dry run"})).toHaveProperty("disabled", true)
        const release = admin.hold("getReverts")
        admin.reverts[0].state = RevertState.DONE
        await tick()
        await tick(3 * REVERT_READ_MS)
        expect(admin.askedFor("getReverts")).toHaveLength(4)
        expect(screen.getByText(/Dry run · Reads the season/)).toBeTruthy()
        release()
        await tick(0)
        expect(screen.getByText("Dry run · Done")).toBeTruthy()
        expect(screen.getByRole("button", {name: "Revert"})).toHaveProperty("disabled", true)
    })

    it("shows an account's coins, its purchases and what each kept", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)

        tool("Coins")

        expect(await screen.findByText("80 coins")).toBeTruthy()
        const [purchase] = within(screen.getByRole("list", {name: "Purchases"})).getAllByRole("listitem")
        expect(purchase.textContent).toContain("2 × Mine for 100 coins · Kept 1, 50 coins back")
        const entries = within(screen.getByRole("list", {name: "Ledger"})).getAllByRole("listitem")
        expect(entries.map(entry => entry.textContent?.split(" · ").slice(1).join(" · "))).toEqual([
            "+50 · Refund", "-100 · Purchase", "+130 · Missions",
        ])
        expect(admin.askedFor("getCoins")).toEqual([{accountId: ACCOUNT, limit: 50}])
    })

    it("grants the charges picked, and says what fit", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)

        tool("Charges")
        const grant = () => screen.getByRole("button", {name: "Grant"}) as HTMLButtonElement
        expect(grant().disabled).toBe(true)

        expect(screen.queryByRole("checkbox")).toBeNull()
        expect(screen.getAllByRole("spinbutton").map(field => field.closest("label")?.textContent)).toEqual([
            "Refills", "Bombs", "Enclosures", "Spread clicks", "Shields", "Viruses", "Mines", "Rallies", "Traps",
        ])
        fireEvent.change(screen.getByRole("spinbutton", {name: "Bombs"}), {target: {value: "2"}})
        fireEvent.change(screen.getByRole("spinbutton", {name: "Enclosures"}), {target: {value: "3"}})
        fireEvent.click(grant())
        expect(screen.getByText("Give BraveFox42 2 bombs and 3 enclosures?")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", {name: "Yes, grant"}))

        expect(await screen.findByText("It held 2 enclosures. It holds 2 bombs and 3 enclosures.")).toBeTruthy()
        expect(admin.askedFor("grantCharges")).toEqual([{
            accountId: ACCOUNT, refills: 0, bombs: 2, enclosures: 3, spreadClicks: 0, shields: 0, viruses: 0, mines: 0, rallies: 0, traps: 0,
        }])
    })

    it("maxes out every charge in one tap, and says what fit", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)

        tool("Charges")
        fireEvent.click(screen.getByRole("button", {name: "Max out"}))
        expect(screen.getByText("Give BraveFox42 every charge, as many as fit?")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", {name: "Yes, max out"}))

        expect(await screen.findByText("It held 2 enclosures. It holds 2 bombs and 3 enclosures.")).toBeTruthy()
        expect(admin.askedFor("grantCharges")).toEqual([{
            accountId: ACCOUNT, refills: 99, bombs: 99, enclosures: 99, spreadClicks: 99, shields: 99, viruses: 99, mines: 99, rallies: 99, traps: 99,
        }])
    })

    it("lets an account change flag at once, and says when the rules lock every flag", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)

        tool("Flag")
        fireEvent.click(screen.getByRole("button", {name: "Allow a change now"}))
        expect(screen.getByText("Let BraveFox42 change flag now, without the hour of wait?")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", {name: "Yes, allow a change now"}))
        expect(await screen.findByText("Done. The next change of flag goes at once.")).toBeTruthy()
        expect(admin.askedFor("releaseAllegiance")).toEqual([{accountId: ACCOUNT}])
        cleanup()

        admin.flagsLocked = true
        render(<Page admin={admin} first={account}/>)
        tool("Flag")
        confirm("Allow a change now", "Yes, allow a change now")
        expect(await screen.findByText("Done, but the rules in force lock every flag: the change waits for them to end.")).toBeTruthy()
    })

    it("renames an account and shows the new name at the top", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)

        tool("Name")
        expect((screen.getByRole("button", {name: "Rename"}) as HTMLButtonElement).disabled).toBe(true)
        fireEvent.change(screen.getByRole("textbox", {name: "New name"}), {target: {value: " Ada_L "}})
        fireEvent.click(screen.getByRole("button", {name: "Rename"}))
        expect(screen.getByText("Rename BraveFox42 to Ada_L?")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", {name: "Yes, rename"}))

        expect(await screen.findByText("Renamed to Ada_L.")).toBeTruthy()
        expect(admin.askedFor("renamePlayer")).toEqual([{accountId: ACCOUNT, name: "Ada_L", reason: ""}])
        expect(await screen.findByRole("heading", {name: "Ada_L France"})).toBeTruthy()
    })

    it("says when the account has no username to change", async () => {
        const admin = new FakeAdmin()
        admin.refuse("renamePlayer", Code.NotFound)
        render(<Page admin={admin} first={account}/>)

        tool("Name")
        fireEvent.change(screen.getByRole("textbox", {name: "New name"}), {target: {value: "Ada"}})
        confirm("Rename", "Yes, rename")

        expect(await screen.findByText(NO_USERNAME)).toBeTruthy()
    })

    it("shows an account's Discord link, unlinks it, and says it is not linked any more", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)

        tool("Discord")
        expect(await screen.findByText("80351110224678912")).toBeTruthy()
        fireEvent.click(screen.getByRole("button", {name: "Unlink Discord"}))
        expect(screen.getByText(/^Unlink BraveFox42 from Discord\?/)).toBeTruthy()
        fireEvent.click(screen.getByRole("button", {name: "Yes, unlink discord"}))

        expect(await screen.findByText(/Not linked: the game offers BraveFox42 to join Discord/)).toBeTruthy()
        expect(admin.askedFor("unlinkPlayer")).toEqual([{accountId: ACCOUNT}])
        expect(admin.askedFor("getPlayerLink")).toEqual([{accountId: ACCOUNT}, {accountId: ACCOUNT}])
    })

    it("says Discord pings are off when the alerts module is", async () => {
        const admin = new FakeAdmin()
        admin.refuse("getPlayerLink", Code.Unimplemented)
        render(<Page admin={admin} first={account}/>)

        tool("Discord")

        expect(await screen.findByText(ALERTS_OFF)).toBeTruthy()
    })

    it("mutes an account, and offers neither a mute nor charges to an address", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)
        tool("Mute")
        confirm("Mute", "Yes, mute")
        expect(await screen.findByText(/^Muted until /)).toBeTruthy()
        cleanup()

        render(<Page admin={admin} first={address}/>)
        expect(screen.getAllByRole("tab").map(tab => tab.textContent)).toEqual(["Ban", "Unban", "Revert"])
        expect(screen.queryByText("Not muted")).toBeNull()
    })

    it("shares the mark between an active mute, its tool and history, then refreshes both reads", async () => {
        const admin = new FakeAdmin()
        admin.muting = new GetMuteResponse({mutedUntil: Timestamp.fromDate(AT), mutedAccountId: ACCOUNT, decisionId: "mute"})
        admin.moderation[0].decisionId = "mute"
        admin.decisions.records.push(new GetDecisionResponse({facts: {decisionId: "mute"}}))
        admin.decisions.onMarked = () => { admin.muting = new GetMuteResponse() }
        render(<Page admin={admin} first={account}/>)
        await waitFor(() => expect(screen.getAllByText("Mark as wrong")).toHaveLength(2))
        tool("Unmute")
        const panel = within(screen.getByRole("tabpanel", {name: "Unmute"}))
        expect(panel.queryByRole("button", {name: "Unmute"})).toBeNull()
        fireEvent.click(await panel.findByText("Mark as wrong"))
        expect(admin.askedFor("getDecision")).toHaveLength(1)
        fireEvent.click(panel.getByText("Yes, mark as wrong"))
        expect(await screen.findByText("Not muted")).toBeTruthy()
        expect(await screen.findByText("Marked wrong")).toBeTruthy()
        expect(admin.askedFor("listModeration")).toHaveLength(2)
        expect(admin.askedFor("unmute")).toEqual([])
    })

    it("says until when an account is muted, unmutes it, and reads it again", async () => {
        const admin = new FakeAdmin()
        admin.muting = new GetMuteResponse({mutedUntil: Timestamp.fromDate(AT), mutedAccountId: ACCOUNT})
        render(<Page admin={admin} first={account}/>)
        expect(await screen.findByText(`Muted until ${timeOf(AT)}`)).toBeTruthy()

        tool("Unmute")
        admin.muting = new GetMuteResponse()
        confirm("Unmute", "Yes, unmute")
        expect(await screen.findByText(/^Unmuted\. The mute was until .*\.$/)).toBeTruthy()
        expect(await screen.findByText("Not muted")).toBeTruthy()
        expect(admin.askedFor("unmute")).toEqual([{accountId: ACCOUNT, kind: MuteKind.CHAT, reason: ""}])

        admin.refuse("unmute", Code.NotFound)
        confirm("Unmute", "Yes, unmute")
        expect(await screen.findByText("This player has no mute of its own to lift.")).toBeTruthy()
    })

    it("shows the account's moderation history, why each was done and whether Claude did it", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)

        const history = within(await screen.findByRole("region", {name: "Moderation history"}))
        expect(await history.findByText("GIFs muted for 15 minutes")).toBeTruthy()
        expect(history.getByText("a gore GIF, 2nd offence")).toBeTruthy()
        expect(history.getByText("Claude").className).toContain("badge-app")
        expect(history.getByText("Renamed from Hitler88 to Player42")).toBeTruthy()
        expect(history.getByText("Operator").title).toBe("account-operator")
    })

    it("sends the reason typed with a mute, and reads the history again", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)
        await screen.findByText("GIFs muted for 15 minutes")

        tool("Mute")
        fireEvent.change(screen.getByRole("textbox", {name: "Reason (optional)"}), {target: {value: " spam, 2nd offence "}})
        confirm("Mute", "Yes, mute")

        expect(await screen.findByText(/^Muted until /)).toBeTruthy()
        expect((admin.askedFor("mute") as {reason: string}[])[0].reason).toBe("spam, 2nd offence")
        await waitFor(() => expect(admin.askedFor("listModeration")).toHaveLength(2))
    })

    it("reads no history for an address: the chat and the names are an account's", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={address}/>)

        await screen.findByRole("tab", {name: "Revert"})
        expect(screen.queryByRole("region", {name: "Moderation history"})).toBeNull()
        expect(admin.askedFor("listModeration")).toEqual([])
    })

    it("mutes the GIFs of an account alone, and says so beside the mute of the chat", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)
        tool("Mute")
        fireEvent.change(screen.getByRole("combobox", {name: "Mute what"}), {target: {value: String(MuteKind.GIFS)}})
        admin.gifMuting = new GetMuteResponse({mutedUntil: Timestamp.fromDate(AT), mutedAccountId: ACCOUNT})
        confirm("Mute", "Yes, mute")

        expect(await screen.findByText(/^GIFs muted until .*\.$/)).toBeTruthy()
        expect((admin.askedFor("mute") as {kind: MuteKind}[])[0].kind).toBe(MuteKind.GIFS)
        expect(await screen.findByText(`GIFs muted until ${timeOf(AT)}`)).toBeTruthy()
        expect(screen.getByText("Not muted")).toBeTruthy()
    })

    it("says when the mute that holds an account was given on its network", async () => {
        const admin = new FakeAdmin()
        admin.muting = new GetMuteResponse({mutedUntil: Timestamp.fromDate(AT), mutedAccountId: "account-household"})
        render(<Page admin={admin} first={account}/>)

        expect(await screen.findByText(`Muted until ${timeOf(AT)}, by a mute on its network`)).toBeTruthy()
    })
})

describe("the ban panel", () => {
    const account: Opened = {caller: {accountId: ACCOUNT}, name: "BraveFox42"}
    const RING = "6a1d2c3b-4e5f-4a7b-8c9d-0e1f2a3b4c5d"
    const until = new Date(AT.getTime() + 7 * 86_400_000)

    function banned() {
        return new InspectPlayerResponse({
            clicks: 42, scope: "203.0.113.7", banned: true, bannedUntil: Timestamp.fromDate(until), offence: 2,
        })
    }

    function given(cause: BanCause, on: BanEntry["caller"] = {case: "accountId", value: ACCOUNT}) {
        return new BanEntry({
            caller: on, at: Timestamp.fromDate(AT), change: BanChange.GIVEN, offence: 2, until: Timestamp.fromDate(until), cause,
        })
    }

    function byJury() {
        return new BanCause({by: {case: "jury", value: new JuryVerdict({
            clickedBy: RING, ring: [RING, ACCOUNT], warnedBefore: true,
            readings: [
                new WatchdogReading({watchdog: "rotator", level: "suspect", evidence: "rotation accounts=2"}),
                new WatchdogReading({watchdog: "metronome", level: "clear"}),
            ],
            clicks: 1541, activeFor: new Duration({seconds: 3264n}), longestGap: new Duration({seconds: 363n}),
            topCountry: "br", topCountryClicks: 1541,
        })}})
    }

    function byClaude(reason: string) {
        return new BanCause({by: {case: "operator", value: new OperatorAct({operatorAccountId: ACCOUNT, client: "Claude", reason})}})
    }

    it("says why the jury banned: the readings at the time, the ring, and the warning that lowered the bar", async () => {
        const admin = new FakeAdmin()
        admin.inspection = banned()
        admin.bans = [given(byJury())]
        render(<Page admin={admin} first={account}/>)

        const panel = await screen.findByRole("region", {name: "Bans"})
        expect(await within(panel).findByText("Jury")).toBeTruthy()
        expect(within(panel).getByText("offence 2")).toBeTruthy()
        expect(within(panel).getByText("7 days ban")).toBeTruthy()
        expect(within(panel).getByText("rotator")).toBeTruthy()
        expect(within(panel).queryByText("metronome")).toBeNull()
        expect(within(panel).getByText("Ring warned before: a suspect reading was enough")).toBeTruthy()
        expect(within(panel).getByRole("button", {name: `${RING.slice(0, 8)} (clicked)`})).toBeTruthy()
        expect(within(panel).getByText(/^1541 clicks in /)).toBeTruthy()
        expect(within(panel).getByText('metronome=clear')).toBeTruthy()
        expect(admin.askedFor("listBans")).toContainEqual({accountId: ACCOUNT, scope: "203.0.113.7"})
    })

    it("shows a deleted account of the ring as deleted, with no button", async () => {
        const admin = new FakeAdmin()
        admin.inspection = banned()
        admin.bans = [given(new BanCause({by: {case: "jury", value: new JuryVerdict({
            ring: ["", ACCOUNT], readings: [new WatchdogReading({watchdog: "rotator", level: "suspect", evidence: "rotation accounts=2"})],
        })}}))]
        render(<Page admin={admin} first={account}/>)

        const panel = await screen.findByRole("region", {name: "Bans"})
        expect(await within(panel).findByText("deleted account")).toBeTruthy()
        expect(within(panel).getAllByRole("button").some(button => button.textContent === "")).toBe(false)
    })

    it("says who banned and why, and that the ban reaches the account through its address", async () => {
        const admin = new FakeAdmin()
        admin.inspection = banned()
        admin.bans = [given(byClaude("Spam bots"), {case: "scope", value: "203.0.113.7"})]
        render(<Page admin={admin} first={account}/>)

        const panel = await screen.findByRole("region", {name: "Bans"})
        expect(await within(panel).findByText("Claude")).toBeTruthy()
        expect(within(panel).getByText("Spam bots")).toBeTruthy()
        expect(within(panel).getByText(/^Banned through its address/)).toBeTruthy()
    })

    it("says a ban given before reasons were kept has no kept reason, never that it has none", async () => {
        const admin = new FakeAdmin()
        admin.inspection = banned()
        render(<Page admin={admin} first={account}/>)

        const panel = await screen.findByRole("region", {name: "Bans"})
        expect(await within(panel).findByText("Why: not kept. This ban was given before bans kept their reason.")).toBeTruthy()
        expect(within(panel).queryByText("No reason given.")).toBeNull()
    })

    it("lists a lifted ban, who lifted it and why, once the player is free", async () => {
        const admin = new FakeAdmin()
        const lift = new BanEntry({
            caller: {case: "accountId", value: ACCOUNT}, at: Timestamp.fromDate(new Date(AT.getTime() + 3_600_000)),
            change: BanChange.LIFTED, offence: 2, until: Timestamp.fromDate(until), cause: byClaude("False positive"),
        })
        admin.bans = [lift, given(byJury())]
        render(<Page admin={admin} first={account}/>)

        const panel = await screen.findByRole("region", {name: "Bans"})
        expect(within(panel).getByRole("heading", {name: "Past bans"})).toBeTruthy()
        expect(await within(panel).findByText("Lifted offence 2")).toBeTruthy()
        expect(within(panel).getByText("False positive")).toBeTruthy()
        expect(within(panel).getByText("Banned 7 days, offence 2, until")).toBeTruthy()
        expect(within(panel).getByText("Jury")).toBeTruthy()
    })

    it("sends the reason typed with a ban and with a lift, then reads the bans again", async () => {
        const admin = new FakeAdmin()
        render(<Page admin={admin} first={account}/>)
        await screen.findByText(/^42 in /)

        fireEvent.change(screen.getByRole("textbox", {name: "Reason (optional)"}), {target: {value: "  Ring of alts  "}})
        confirm("Ban", "Yes, ban")
        await screen.findByText(/^Banned until .*, offence 2\.$/)
        expect(admin.askedFor("banPlayer")).toEqual([{accountId: ACCOUNT, duration: undefined, reason: "Ring of alts"}])
        await waitFor(() => expect(admin.askedFor("listBans")).toHaveLength(2))

        tool("Unban")
        fireEvent.change(screen.getByRole("textbox", {name: "Reason (optional)"}), {target: {value: "Wrong player"}})
        confirm("Unban", "Yes, unban")
        await screen.findByText(/^Lifted offence 2/)
        expect(admin.askedFor("unbanPlayer")).toEqual([{accountId: ACCOUNT, reason: "Wrong player"}])
    })
})
