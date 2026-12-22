import {describe, expect, it, vi} from "vitest"
import {FAKE_YOU} from "./fakeAccounts.ts"
import {FakeCosmetics} from "./fakeCosmetics.ts"
import {FakeFlagsBackend} from "./fakeFlagsBackend.ts"
import {FakeFlagSubmissions} from "./fakeFlagSubmissions.ts"
import {FakePresenceBackend} from "./fakePresenceBackend.ts"
import {FakeShop} from "./fakeShop.ts"
import {FakeWallet} from "./fakeWallet.ts"
import {WalletRefused} from "./wallet.ts"

const pack = () => ({operationId: crypto.randomUUID(), quantity: 350, cents: 980, startsNow: true, liveMode: false})
const freeze = () => ({operationId: crypto.randomUUID(), sku: "freeze", cost: 5, startsNow: true, liveMode: false})
const picture = {url: "blob:fake", width: 600, height: 400, stretch: false, focusX: 0.5, focusY: 0.5}
const origin = "https://game.test"

describe("the development wallet", () => {
    it("keeps card-free methods off unless the local demo opts in, then offers the German choice", async () => {
        const standard = new FakeWallet(true, () => "a", () => true)
        const enabled = new FakeWallet(true, () => "a", () => true, undefined, "de")
        const turkey = new FakeWallet(true, () => "a", () => true, undefined, "tr")
        expect((await standard.catalog())?.packs.map(pack => pack.methods)).toEqual([["card"], ["card"], ["card"], ["card"], ["card"]])
        expect((await enabled.catalog())?.packs.map(pack => pack.methods)).toEqual([
            ["card", "paysafecard", "phoneCredit"], ["card", "paysafecard", "phoneCredit"], ["card", "paysafecard"], ["card", "paysafecard"], ["card"],
        ])
        expect((await turkey.catalog())?.packs.map(pack => pack.methods)).toEqual([["card", "epin"], ["card", "epin"], ["card", "epin"], ["card", "epin"], ["card"]])
    })

    it("scopes each operation to its buyer and never changes the reviewed terms on replay", async () => {
        let buyer: string | undefined
        const grant = vi.fn(() => true)
        const wallet = new FakeWallet(true, () => buyer, grant)
        const catalog = await wallet.catalog()
        expect(catalog).toMatchObject({liveMode: false, enabled: true, topUpsPaused: false})
        expect(catalog?.packs).toEqual([
            {quantity: 50, cents: 200, methods: ["card"]}, {quantity: 125, cents: 400, methods: ["card"]}, {quantity: 350, cents: 980, methods: ["card"]},
            {quantity: 1000, cents: 2400, methods: ["card"]}, {quantity: 3000, cents: 6000, methods: ["card"]},
        ])
        expect(catalog?.prices).toEqual({
            "nameplate.solar": 75, "nameplate.aurora": 75, "nameplate.tidal": 75, "frame.orbit": 75, "emotes.rivals": 50,
            "pack.pl": 125, "pack.pw": 125, "pack.void": 125, "flag.week": 125, "flag.month": 350, "flag.year": 3000, freeze: 5, repair: 15,
        })
        await expect(wallet.mine()).rejects.toBeInstanceOf(WalletRefused)
        buyer = "a"
        expect(await new FakeWallet(false, () => buyer, grant).catalog()).toBeUndefined()
        const request = pack()
        await expect(wallet.create({...request, startsNow: false})).rejects.toBeInstanceOf(WalletRefused)
        await expect(wallet.create({...request, cents: 979})).rejects.toBeInstanceOf(WalletRefused)
        await expect(wallet.create({...request, quantity: 15, cents: 60})).rejects.toBeInstanceOf(WalletRefused)
        const order = await wallet.create(request)
        expect(order.liveMode).toBe(false)
        await expect(wallet.create({...request, liveMode: true})).rejects.toBeInstanceOf(WalletRefused)
        expect(await wallet.create(request)).toEqual(order)
        await expect(wallet.create({...request, quantity: 125, cents: 400})).rejects.toBeInstanceOf(WalletRefused)
        await expect(wallet.spend({...freeze(), operationId: request.operationId})).rejects.toBeInstanceOf(WalletRefused)
        const item = freeze()
        const [first, second] = await Promise.all([wallet.spend(item), wallet.spend(item)])
        expect(first.liveMode).toBe(false)
        await expect(wallet.spend({...item, liveMode: true})).rejects.toBeInstanceOf(WalletRefused)
        expect(first.id).toBe(second.id)
        expect(grant).toHaveBeenCalledOnce()
        expect((await wallet.mine()).balance).toBe(345)
        await expect(wallet.spend({...item, sku: "pack.pl", cost: 125})).rejects.toBeInstanceOf(WalletRefused)
        await expect(wallet.spend({...freeze(), sku: "bonus"})).rejects.toBeInstanceOf(WalletRefused)
        buyer = "b"
        await expect(wallet.topUp(order.id)).rejects.toMatchObject({reason: "not-found"})
        await expect(wallet.receipt(item.operationId)).rejects.toMatchObject({reason: "not-found"})
        expect(await wallet.mine()).toEqual({liveMode: false, balance: 0, activity: []})
        expect((await wallet.create(request)).id).not.toBe(order.id)
        buyer = "a"
        expect((await wallet.mine()).balance).toBe(345)
    })

    it("settles payments and delivery independently, with cumulative refunds and a negative balance", async () => {
        const grant = vi.fn(() => true)
        const wallet = new FakeWallet(true, () => "a", grant)
        wallet.respondSpend("processing")
        wallet.respondTopUp("processing")
        const terms = {...pack(), sku: "freeze", quantity: 15, cents: 60}
        await expect(wallet.create({...terms, quantity: 20, cents: 80})).rejects.toBeInstanceOf(WalletRefused)
        const order = await wallet.create(terms)
        expect(order.balance).toBe(0)
        wallet.settleTopUp("paid")
        wallet.settleTopUp("paid")
        expect((await wallet.topUp(order.id)).balance).toBe(15)
        expect(grant).not.toHaveBeenCalled()
        const spend = await wallet.spend(freeze())
        expect(spend).toMatchObject({state: "processing", balance: 10})
        await expect(wallet.spend(freeze())).rejects.toBeInstanceOf(WalletRefused)
        await Promise.all([wallet.settleSpend("delivered"), wallet.settleSpend("delivered")])
        expect(grant).toHaveBeenCalledOnce()
        wallet.settleTopUp("reversed", order.id, 21)
        wallet.settleTopUp("reversed", order.id, 10)
        expect(await wallet.topUp(order.id)).toMatchObject({
            quantity: 15, cents: 60, balance: 5, refundedCents: 21, revokedShekels: 5, state: "paid",
        })
        expect((await wallet.mine()).activity[1]).toMatchObject({delta: 10, cents: 39, refundedCents: 21, revokedShekels: 5})
        wallet.settleTopUp("reversed")
        wallet.settleTopUp("reversed")
        expect((await wallet.mine()).balance).toBe(-5)
        await expect(wallet.spend(freeze())).rejects.toBeInstanceOf(WalletRefused)
    })

    it("keeps the lost streak through a delayed payment, a new UTC day and the player's first take", async ({onTestFinished}) => {
        const time = vi.spyOn(Date, "now").mockReturnValue(Date.parse("2026-12-22T23:59:00Z"))
        onTestFinished(() => time.mockRestore())
        let buyer = FAKE_YOU
        const progression = new FakePresenceBackend()
        const wallet = new FakeWallet(true, () => buyer, () => false, undefined, undefined, progression)
        const clicker = progression.counting({clickTile: async () => {}})
        const repairDay = "2026-12-22"
        const repair = {...freeze(), sku: "repair", cost: 15, repairDay}
        const payment = {...pack(), sku: "repair", quantity: 15, cents: 60, repairDay}
        expect(await wallet.repair()).toBeUndefined()
        progression.missDays(2)
        expect(await wallet.repair()).toEqual({lostOn: repairDay, days: 9, expiresAt: Date.parse("2026-12-23")})
        await expect(wallet.create({...payment, repairDay: "2026-12-21"})).rejects.toBeInstanceOf(WalletRefused)
        wallet.respondTopUp("processing")
        const order = await wallet.create(payment)
        expect(order).toMatchObject({state: "processing", repairDay})
        await clicker.clickTile(1, "fr")
        expect(progression.badgeOf(buyer)?.streak).toBe(1)
        time.mockReturnValue(Date.parse("2026-12-23T00:05:00Z"))
        expect(await wallet.repair()).toBeUndefined()
        wallet.settleTopUp("paid")
        expect(await wallet.topUp(order.id)).toMatchObject({state: "paid", balance: 15, repairDay})
        expect(await wallet.repair()).toEqual({lostOn: repairDay, days: 9, expiresAt: Date.parse("2026-12-23T00:35:00Z")})
        buyer = "another"
        expect(await wallet.repair()).toBeUndefined()
        buyer = FAKE_YOU
        await clicker.clickTile(2, "fr")
        const level = progression.ownLevel()
        expect(progression.badgeOf(buyer)?.streak).toBe(2)
        await expect(wallet.spend({...repair, repairDay: "2026-12-21"})).rejects.toBeInstanceOf(WalletRefused)
        wallet.respondSpend("processing")
        expect(await wallet.spend(repair)).toMatchObject({state: "processing", balance: 0, repairDay})
        expect(await wallet.repair()).toBeUndefined()
        time.mockReturnValue(Date.parse("2026-12-23T00:36:00Z"))
        await wallet.settleSpend("delivered")
        expect(await wallet.spend(repair)).toMatchObject({state: "delivered", balance: 0, repairDay})
        expect(await progression.progress(buyer)).toMatchObject({streakCurrent: 13, freezesHeld: 1, level})
        expect(await wallet.repair()).toBeUndefined()
        await expect(wallet.spend({...repair, repairDay: "2026-12-21"})).rejects.toBeInstanceOf(WalletRefused)
        await expect(wallet.create({...payment, repairDay: "2026-12-21"})).rejects.toBeInstanceOf(WalletRefused)
    })

    it("covers midnight when a confirmed repair is delivered the next day", async ({onTestFinished}) => {
        const time = vi.spyOn(Date, "now").mockReturnValue(Date.parse("2026-12-22T23:59:00Z"))
        onTestFinished(() => time.mockRestore())
        const progression = new FakePresenceBackend()
        const wallet = new FakeWallet(true, () => FAKE_YOU, () => false, undefined, undefined, progression)
        progression.missDays(2)
        await wallet.create(pack())
        wallet.respondSpend("processing")
        const receipt = await wallet.spend({...freeze(), sku: "repair", cost: 15, repairDay: "2026-12-22"})
        expect(await wallet.repair()).toBeUndefined()
        time.mockReturnValue(Date.parse("2026-12-23T00:01:00Z"))
        await wallet.settleSpend("delivered")
        expect(await wallet.receipt(receipt.operationId)).toMatchObject({state: "delivered"})
        expect(progression.badgeOf(FAKE_YOU)?.streak).toBe(12)
    })

    it("lets a funded player repair once before playing and still earn the day's XP", async () => {
        const progression = new FakePresenceBackend()
        const wallet = new FakeWallet(true, () => FAKE_YOU, () => false, undefined, undefined, progression)
        await wallet.create(pack())
        progression.missDays(1)
        expect(await wallet.repair()).toBeUndefined()
        progression.missDays(1)
        const repair = {...freeze(), sku: "repair", cost: 15, repairDay: (await wallet.repair())?.lostOn}
        const level = progression.ownLevel()
        expect(await wallet.spend(repair)).toMatchObject({state: "delivered", balance: 335})
        expect(await progression.progress(FAKE_YOU)).toMatchObject({streakCurrent: 11, level})
        await expect(wallet.spend({...repair, operationId: crypto.randomUUID()})).rejects.toBeInstanceOf(WalletRefused)
        await progression.counting({clickTile: async () => {}}).clickTile(1, "fr")
        expect(progression.ownLevel().xp).toBe(level.xp + 101)
        expect(progression.badgeOf(FAKE_YOU)?.streak).toBe(12)
        expect((await wallet.mine()).balance).toBe(335)
    })

    it("allows a pack to keep a repair open but never extends it on a second checkout during grace", async ({onTestFinished}) => {
        const time = vi.spyOn(Date, "now").mockReturnValue(Date.parse("2026-12-22T23:59:00Z"))
        onTestFinished(() => time.mockRestore())
        const progression = new FakePresenceBackend()
        const wallet = new FakeWallet(true, () => FAKE_YOU, () => false, undefined, undefined, progression)
        progression.missDays(2)
        await wallet.create(pack())
        time.mockReturnValue(Date.parse("2026-12-23T00:15:00Z"))
        await wallet.create(pack())
        expect((await wallet.repair())?.expiresAt).toBe(Date.parse("2026-12-23T00:29:00Z"))
        time.mockReturnValue(Date.parse("2026-12-23T00:29:00Z"))
        expect(await wallet.repair()).toBeUndefined()
        await expect(wallet.spend({...freeze(), sku: "repair", cost: 15, repairDay: "2026-12-22"})).rejects.toBeInstanceOf(WalletRefused)
        expect((await wallet.mine()).balance).toBe(700)
    })

    it("refunds a delayed repair when another freeze already saved the same streak", async () => {
        const progression = new FakePresenceBackend()
        const wallet = new FakeWallet(true, () => FAKE_YOU, () => false, undefined, undefined, progression)
        progression.missDays(2)
        await wallet.create(pack())
        wallet.respondSpend("processing")
        const repair = await wallet.spend({...freeze(), sku: "repair", cost: 15, repairDay: (await wallet.repair())?.lostOn})
        progression.grantFreezes(1)
        await wallet.settleSpend("delivered")
        expect(await wallet.receipt(repair.operationId)).toMatchObject({state: "refunded", balance: 350})
        expect(await wallet.repair()).toBeUndefined()
        expect(progression.badgeOf(FAKE_YOU)?.streak).toBe(11)
    })

    it("grants the actual wearable set to its buyer only and respects the freeze cap", async () => {
        let buyer = FAKE_YOU
        const pieces = new FakeCosmetics(() => buyer, origin, {bookId: "s7", number: 7, startsAt: 0, endsAt: 10_000})
        const progression = new FakePresenceBackend()
        const wallet = new FakeWallet(true, () => buyer, (id, spend) =>
            spend.sku === "freeze" ? progression.grantFreezes(1) === 1 : pieces.grant(id, spend.sku))
        await wallet.create(pack())
        const pl = {...freeze(), sku: "pack.pl", cost: 125}
        expect(await wallet.spend(pl)).toMatchObject({state: "delivered", balance: 225})
        expect((await pieces.getMyCosmetics()).owned.map(item => item.itemId)).toEqual(["frame.pl", "emotes.pl", "effect.pl"])
        await pieces.equipCosmetic("frame", "frame.pl")
        expect((await pieces.getMyCosmetics()).worn.frame).toBe("frame.pl")
        expect(pieces.sources).toEqual([])
        expect(await wallet.spend({...pl, operationId: crypto.randomUUID()})).toMatchObject({state: "refunded", balance: 225})
        expect((await wallet.spend(freeze())).state).toBe("delivered")
        expect(await wallet.spend(freeze())).toMatchObject({state: "refunded", balance: 220})
        expect((await progression.progress(FAKE_YOU))?.freezesHeld).toBe(2)
        buyer = "b"
        expect((await pieces.getMyCosmetics()).owned).toEqual([])
        expect(pieces.grant(FAKE_YOU, "frame.orbit")).toBe(false)
    })

    it("grants one-time flag time and refunds only the original buyer once when a paid submission is rejected", async () => {
        let buyer = "a"
        const flags = new FakeFlagsBackend(async () => picture)
        const submissions = new FakeFlagSubmissions(flags, async () => true, async () => picture, 0)
        const shop = new FakeShop(flags, submissions, async () => true, origin, 0, 0)
        const changed = vi.fn()
        const wallet = new FakeWallet(true, () => buyer, (id, spend, onRejected) =>
            shop.grantTime("month", spend.target!, () => buyer === id, onRejected), changed)
        const submit = async (name: string) => submissions.submitFlag({
            uploadId: await submissions.uploadPicture(new Blob(["png"], {type: "image/png"})), name,
            pin: {latitude: 20, longitude: 30},
        })
        const sent = await submit("New City")
        const purchase = {...freeze(), sku: "flag.month", cost: 350, target: {kind: "submission" as const, id: sent.id}}
        await wallet.create(pack())
        expect(await wallet.spend(purchase)).toMatchObject({state: "delivered", balance: 0})
        expect((await submissions.myFlags()).submissions[0].paid).toBe(true)
        submissions.reject()
        submissions.reject()
        expect(changed).toHaveBeenCalledOnce()
        expect(await wallet.receipt(purchase.operationId)).toMatchObject({state: "refunded", balance: 350})
        expect((await wallet.mine()).activity[0]).toMatchObject({state: "refunded", delta: 0, returnedShekels: 350, cents: 0})
        expect(await wallet.spend(purchase)).toMatchObject({state: "refunded", balance: 350})
        const again = await submit("Next City")
        await wallet.spend({...purchase, operationId: crypto.randomUUID(), target: {...purchase.target, id: again.id}})
        buyer = "b"
        submissions.reject()
        expect((await wallet.mine()).balance).toBe(0)
        expect(changed).toHaveBeenCalledOnce()
        buyer = "a"
        expect((await wallet.mine()).balance).toBe(350)
        flags.end("xb")
        const now = Date.now()
        await wallet.spend({...purchase, operationId: crypto.randomUUID(), target: {kind: "flag", flag: "xb"}})
        expect(flags.holds("xb")).toBe(true)
        expect((await flags.listFlags()).find(f => f.code === "xb")?.sold?.endsAt).toBeGreaterThanOrEqual(now + 30 * 86_400_000)
        expect(await shop.myRenewals()).toEqual([])
        expect(shop.sources).toEqual([])
    })
})
