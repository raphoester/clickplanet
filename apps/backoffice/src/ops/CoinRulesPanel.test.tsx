// @vitest-environment jsdom
import {Code} from "@connectrpc/connect"
import {cleanup, fireEvent, render, screen, waitFor, within} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"
import {FakeAdmin} from "../fakeAdmin.ts"
import {SaveRulesRequest} from "../gen/grpc/coins/v1/admin_pb.ts"
import {CoinRulesPanel} from "./CoinRulesPanel.tsx"

afterEach(cleanup)

const COINS = "Coins, 0 is XP only"

// A value of one kind of mission: every kind has a coins and a per field.
const fieldOf = (kind: string, label: string) =>
    within(screen.getByRole("group", {name: kind})).getByLabelText(label) as HTMLInputElement

const type = (kind: string, label: string, value: string) => fireEvent.change(fieldOf(kind, label), {target: {value}})

const saveButton = () => screen.getByRole("button", {name: "Save"}) as HTMLButtonElement

describe("the coin rules page", () => {
    it("shows what each kind of mission pays", async () => {
        render(<CoinRulesPanel coins={new FakeAdmin().coins}/>)

        await screen.findByRole("group", {name: "Take tiles for a country"})
        expect(fieldOf("Take tiles for a country", COINS).value).toBe("1")
        expect(fieldOf("Take tiles for a country", "Per, tiles").value).toBe("10")
        expect(fieldOf("Take tiles on a country's land", COINS).value).toBe("0")
        expect(fieldOf("Answer quizzes", "Per, right answers").value).toBe("1")
        expect(fieldOf("Bomb a country's land", COINS).value).toBe("25")
        expect(screen.getAllByRole("group", {name: /^Offer /})).toHaveLength(22)
        expect((within(screen.getByRole("group", {name: "Offer 10"})).getByLabelText("Item") as HTMLSelectElement).value)
            .toBe("streakFreezes")
        expect(saveButton().disabled).toBe(true)
    })

    it("asks first, says what changes, then saves every rate", async () => {
        const admin = new FakeAdmin()
        render(<CoinRulesPanel coins={admin.coins}/>)
        await screen.findByRole("group", {name: "Catch boxes"})

        type("Catch boxes", COINS, "12")
        type("Take a country's tiles", "Per, tiles", "4")
        expect(screen.getByText("2 changes")).toBeTruthy()
        fireEvent.click(saveButton())

        const changes = within(screen.getByRole("list", {name: "What changes"})).getAllByRole("listitem")
        expect(changes.map(change => change.textContent)).toEqual([
            "Take a country's tiles · Per, tiles 5 → 4",
            "Catch boxes · Coins, 0 is XP only 10 → 12",
        ])
        expect(admin.askedFor("saveCoinRules")).toEqual([])
        fireEvent.click(screen.getByRole("button", {name: "Yes, save"}))

        expect(await screen.findByRole("status")).toHaveProperty("textContent", "Saved.")
        const [saved] = admin.askedFor("saveCoinRules") as SaveRulesRequest[]
        expect(saved.rules?.toJson()).toMatchObject({missions: {
            takeFor: {coins: 1, per: 10}, takeFrom: {coins: 1, per: 4}, takeIn: {coins: 0, per: 1}, takeFromIn: {coins: 3, per: 5},
            catchBoxes: {coins: 12, per: 1}, answerQuizzes: {coins: 15, per: 1}, bombIn: {coins: 25, per: 1},
            shieldTiles: {coins: 20, per: 1}, fortifyTiles: {coins: 1, per: 1},
        }})
        expect(saved.rules?.offers).toHaveLength(22)
        expect(saved.rules?.offers.at(-1)?.toJson()).toEqual({capacity: {kind: "BONUS_KIND_RALLY", level: 1}, price: "300"})
        await waitFor(() => expect(screen.getByText("No change yet")).toBeTruthy())
        expect(admin.askedFor("getCoinRules")).toHaveLength(1)
    })

    it("removes an offer and saves the rest", async () => {
        const admin = new FakeAdmin()
        render(<CoinRulesPanel coins={admin.coins}/>)
        await screen.findByRole("group", {name: "Offer 1"})

        fireEvent.click(screen.getByRole("button", {name: "Remove offer 1"}))
        expect(screen.getByText("1 change")).toBeTruthy()
        fireEvent.click(saveButton())
        fireEvent.click(screen.getByRole("button", {name: "Yes, save"}))

        expect(await screen.findByRole("status")).toHaveProperty("textContent", "Saved.")
        const [saved] = admin.askedFor("saveCoinRules") as SaveRulesRequest[]
        expect(saved.rules?.offers).toHaveLength(21)
        expect(admin.coinRules.offers[0].item.value).toMatchObject({quantity: 4})
    })

    it("adds a streak freeze's offer, says it, and saves it with the rates", async () => {
        const admin = new FakeAdmin()
        render(<CoinRulesPanel coins={admin.coins}/>)
        await screen.findByRole("group", {name: "Offer 1"})

        fireEvent.click(screen.getByRole("button", {name: "Add an offer"}))
        const added = within(screen.getByRole("group", {name: "Offer 23"}))
        fireEvent.change(added.getByLabelText("Item"), {target: {value: "streakFreezes"}})
        fireEvent.change(added.getByLabelText("Quantity"), {target: {value: "2"}})
        fireEvent.change(added.getByLabelText("Price, coins"), {target: {value: "180"}})
        fireEvent.click(saveButton())

        const [change] = within(screen.getByRole("list", {name: "What changes"})).getAllByRole("listitem")
        expect(change.textContent).toContain("Rally capacity level 1 (permanent) for 300 coins → ")
        expect(change.textContent).toMatch(/; 2 × Streak freeze for 180 coins$/)
        fireEvent.click(screen.getByRole("button", {name: "Yes, save"}))

        expect(await screen.findByRole("status")).toHaveProperty("textContent", "Saved.")
        const [saved] = admin.askedFor("saveCoinRules") as SaveRulesRequest[]
        expect(saved.rules?.toJson()).toMatchObject({missions: {takeFor: {coins: 1, per: 10}}})
        expect(saved.rules?.offers.at(-1)?.toJson()).toEqual({streakFreezes: {quantity: 2}, price: "180"})
    })

    it("edits a storage level and its price and warns about duplicate levels", async () => {
        const admin = new FakeAdmin()
        render(<CoinRulesPanel coins={admin.coins}/>)
        const row = within(await screen.findByRole("group", {name: "Offer 11"}))
        const choose = (name: string) => {
            const value = row.getByRole("option", {name}).getAttribute("value")
            fireEvent.change(row.getByLabelText("Item"), {target: {value}})
        }
        expect(row.queryByLabelText("Quantity")).toBeNull()
        expect(fieldOf("Offer 11", "Level").value).toBe("1")
        choose("Spread click capacity")
        expect(fieldOf("Offer 11", "Price, coins").value).toBe("300")
        expect(screen.getByRole("alert").textContent).toContain("repeats a permanent upgrade")
        expect(saveButton().disabled).toBe(true)

        type("Offer 11", "Level", "3")
        type("Offer 11", "Price, coins", "975")
        expect(screen.queryByRole("alert")).toBeNull()
        fireEvent.click(saveButton())
        expect(screen.getByRole("list", {name: "What changes"}).textContent).toContain("Spread click capacity level 3 (permanent) for 975 coins")
        fireEvent.click(screen.getByRole("button", {name: "Yes, save"}))

        expect(await screen.findByRole("status")).toHaveProperty("textContent", "Saved.")
        expect(admin.coinRules.offers[10].toJson()).toEqual({capacity: {kind: "BONUS_KIND_SPREAD_CLICKS", level: 3}, price: "975"})
        expect(fieldOf("Offer 11", "Price, coins").value).toBe("975")
    })

    it("keeps a value that is not whole from the server", async () => {
        render(<CoinRulesPanel coins={new FakeAdmin().coins}/>)
        await screen.findByRole("group", {name: "Shield tiles"})

        type("Shield tiles", "Per, tiles", "")

        expect(screen.getByRole("alert").textContent).toBe("Shield tiles · Per, tiles: a whole number.")
        expect(saveButton().disabled).toBe(true)
    })

    it("quotes the server when it refuses the rates", async () => {
        const admin = new FakeAdmin()
        admin.refuse("saveCoinRules", Code.InvalidArgument)
        render(<CoinRulesPanel coins={admin.coins}/>)
        await screen.findByRole("group", {name: "Fortify tiles"})

        type("Fortify tiles", "Per, tiles", "0")
        fireEvent.click(saveButton())
        fireEvent.click(screen.getByRole("button", {name: "Yes, save"}))

        expect((await screen.findByRole("alert")).textContent).toContain("The server refused it")
    })

    it("says a read that failed, and reads again", async () => {
        const admin = new FakeAdmin()
        admin.refuse("getCoinRules", Code.Unavailable)
        render(<CoinRulesPanel coins={admin.coins}/>)

        const again = await screen.findByRole("button", {name: "Try again"})
        admin.refusals.delete("getCoinRules")
        fireEvent.click(again)

        expect(await screen.findByRole("group", {name: "Catch boxes"})).toBeTruthy()
    })
})
