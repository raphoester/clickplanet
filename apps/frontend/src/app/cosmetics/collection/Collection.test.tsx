// @vitest-environment jsdom
import {readFileSync} from "node:fs"
import {cleanup, fireEvent, render, screen, within} from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import {afterEach, describe, expect, it, vi} from "vitest"
import {speak, translator} from "../../../i18n/page.ts"
import {ENGLISH_TRANSLATOR, Translator} from "../../../i18n/translator.ts"
import {Collection, type CollectionOffer, type CollectionProps} from "./index.ts"
import {SetPicker} from "./SetPicker.tsx"

const solar: CollectionOffer = {
    productId: "nameplate.solar", itemIds: ["nameplate.solar"], liveMode: false, amount: 299, currency: "eur",
}
const ice = {...solar, productId: "nameplate.aurora", itemIds: ["nameplate.aurora"]}
const tidal = {...solar, productId: "nameplate.tidal", itemIds: ["nameplate.tidal"]}
const orbit = {...solar, productId: "frame.orbit", itemIds: ["frame.orbit"]}
const pack = {...solar, productId: "pack.pl", itemIds: ["frame.pl", "emotes.pl", "effect.pl"], amount: 500}
const palau = {...pack, productId: "pack.pw", itemIds: ["frame.pw", "emotes.pw", "effect.pw"]}
const rivals = {...solar, productId: "emotes.rivals", itemIds: ["emotes.rivals"], amount: 199}
const supporter = {...solar, productId: "supporter.26", itemIds: ["badge.26", "frame.26"], season: "26"}

function setup(overrides: Partial<CollectionProps> = {}) {
    let props: CollectionProps = {
        state: "ready",
        player: {displayName: "ميرَا", flag: <span>Flag</span>, earnedTitle: <span>Defender</span>},
        catalog: [solar, ice, tidal, orbit, pack, palau, rivals, supporter],
        selectedProductId: solar.productId,
        ownedItemIds: [],
        equippedItemIds: [],
        onSignIn: vi.fn(),
        onSelect: vi.fn(),
        onBuy: vi.fn(),
        onEquip: vi.fn(),
        onUnequip: vi.fn(),
        onRetry: vi.fn(),
        renderArt: ({itemId, size, player}) =>
            <span data-size={size} data-item={itemId}>{player.flag}<bdi>{player.displayName}</bdi>{player.earnedTitle}</span>,
        ...overrides,
    }
    const {rerender} = render(<Collection {...props}/>)
    return {props, update: (next: Partial<CollectionProps>) => {
        props = {...props, ...next}
        rerender(<Collection {...props}/>)
    }}
}

const button = (name: string | RegExp) => screen.getByRole<HTMLButtonElement>("button", {name})
const click = (name: string | RegExp) => fireEvent.click(button(name))
const preview = () => screen.getByRole("img").firstElementChild!
const consent = () => screen.getByRole<HTMLInputElement>("checkbox")

afterEach(() => {
    cleanup()
    speak(ENGLISH_TRANSLATOR)
})

describe("Collection", () => {
    it("groups all four frames on the same shelf and equips each once for both views", () => {
        const frames = [solar, ice, tidal, orbit]
        const {props, update} = setup({catalog: [...frames, pack, rivals]})
        const categories = within(screen.getByRole("group", {name: "Collection categories"}))
        expect(categories.getAllByRole("button").map(tab => tab.textContent)).toEqual([
            "Frames", "Sets", "Emotes", "My items",
        ])
        const shelf = within(screen.getByRole("group", {name: "Frames"}))
        const choices = shelf.getAllByRole("button")
        const names = ["Sunwing", "Polar ice", "Tidal", "Orbit"]
        expect(choices).toHaveLength(4)
        for (const [index, name] of names.entries()) {
            expect(shelf.getByRole("button", {name: `${name} €2.99`})).toBe(choices[index])
        }
        for (const [index, {productId, itemIds}] of frames.entries()) {
            fireEvent.click(choices[index])
            expect(props.onSelect).toHaveBeenLastCalledWith(productId)
            update({selectedProductId: productId, ownedItemIds: itemIds, equippedItemIds: []})
            expect(screen.getByText("Map and profile")).toBeTruthy()
            expect(screen.getByRole("heading").textContent).toBe(names[index])
            expect(button("Frames").getAttribute("aria-pressed")).toBe("true")
            expect(choices[index].getAttribute("aria-pressed")).toBe("true")
            expect(preview().getAttribute("data-item")).toBe(productId)
            click("Map")
            click("Equip")
            expect(props.onEquip).toHaveBeenLastCalledWith(productId)
            update({equippedItemIds: itemIds})
            click("Profile")
            click("Unequip")
            expect(props.onUnequip).toHaveBeenLastCalledWith(productId)
        }
        expect(props.onEquip).toHaveBeenCalledTimes(frames.length)
        expect(props.onUnequip).toHaveBeenCalledTimes(frames.length)
    })

    it("keeps a single sized stage, the piece buttons and the offer in place through a full try-on", async () => {
        const user = userEvent.setup()
        render(<style>{readFileSync("src/app/cosmetics/collection/Collection.css", "utf8")}</style>)
        const {props} = setup({selectedProductId: pack.productId})
        const stage = document.querySelector(".collection-stage")!
        const pieces = within(screen.getByRole("group", {name: "Try on each piece"})).getAllByRole("button")
        const buy = button("Buy for €5.00")
        // jsdom has no layout engine. Check that the stage owns its size and cannot anchor the shop's scroll.
        const size = getComputedStyle(stage).blockSize
        expect(size).toContain("cqi")
        expect(getComputedStyle(stage).overflowAnchor).toBe("none")

        async function tryOn(control: HTMLElement) {
            control.focus()
            await user.keyboard("{Enter}")
            expect(document.activeElement).toBe(control)
            expect(screen.getByRole("img").closest(".collection-stage")).toBe(stage)
            expect(getComputedStyle(stage).blockSize).toBe(size)
            expect(button("Buy for €5.00")).toBe(buy)
        }

        await tryOn(button("Map"))
        await tryOn(pieces[1])
        expect(screen.queryByRole("button", {name: "Map"})).toBeNull()
        expect(preview().getAttribute("data-size")).toBe("showcase")
        const reactions = within(screen.getByRole("group", {name: "Preview"}))
        for (const reaction of reactions.getAllByRole("button")) await tryOn(reaction)
        await tryOn(pieces[2])
        await tryOn(button("Replay"))
        expect(preview().getAttribute("data-item")).toBe("effect.pl")
        await tryOn(pieces[0])
        expect(preview().getAttribute("data-size")).toBe("tag")
        await tryOn(button("Profile"))
        expect(preview().getAttribute("data-size")).toBe("showcase")
        expect(props.onBuy).not.toHaveBeenCalled()
    })

    it("compares the same piece across countries in one tray and discards the previous consent", () => {
        const onPreview = vi.fn()
        const {props, update} = setup({selectedProductId: pack.productId, initialItemId: "effect.pl", onPreview})
        const countries = screen.getByRole("group", {name: "Sets"})
        expect(within(countries).getAllByRole("button").map(b => b.textContent)).toEqual(["Poland", "Palau"])
        expect(countries.querySelectorAll(".country-flag-sprite:not(.country-flag-blank)")).toHaveLength(2)
        expect(document.querySelectorAll(".collection-tray")).toHaveLength(1)
        expect(button("Poland").getAttribute("aria-pressed")).toBe("true")
        expect(screen.getByRole("img", {name: "Polish eagle"})).toBeTruthy()
        click("Buy for €5.00")
        fireEvent.click(consent())
        click("Palau")
        expect(props.onSelect).toHaveBeenCalledWith(palau.productId)
        expect(onPreview).toHaveBeenCalledWith("effect.pw")
        update({selectedProductId: palau.productId})
        expect(screen.queryByRole("checkbox")).toBeNull()
        expect(button("Palau").getAttribute("aria-pressed")).toBe("true")
        expect(screen.getByRole("heading").textContent).toBe("Palau set")
        expect(screen.getByRole("img", {name: "Moonlit lagoon"})).toBeTruthy()
        expect(button("Capture effect").getAttribute("aria-pressed")).toBe("true")
        expect(preview().getAttribute("data-item")).toBe("effect.pw")
        click("Buy for €5.00")
        expect(consent().checked).toBe(false)
        expect(props.onBuy).not.toHaveBeenCalled()
    })

    it("falls back to the first piece when a supplied set lacks the matching preview", () => {
        const original = {...pack, amount: 400, itemIds: ["frame.pl", "emotes.pl"]}
        const {update} = setup({selectedProductId: palau.productId, initialItemId: "effect.pw",
            orders: [{offer: original, state: "confirmed"}], ownedItemIds: original.itemIds})
        click("Poland")
        update({selectedProductId: pack.productId})
        expect(preview().getAttribute("data-item")).toBe("frame.pl")
        expect(screen.queryByRole("button", {name: /Capture effect/})).toBeNull()
        expect(screen.getByText("Includes Frame and Chat emotes")).toBeTruthy()
        expect(button("Equip Frame")).toBeTruthy()
    })

    it("uses a localized name and emote for the Void in both set pickers", async () => {
        speak(new Translator("ar", {"collection.void": "حزمة Void"}, "ar-EG"))
        const onChoose = vi.fn()
        const products = ["pack.pl", "pack.pw", "pack.void"]
        const {rerender} = render(<SetPicker products={products} selected="pack.pw" onChoose={onChoose}/>)
        const picker = screen.getByRole("combobox", {name: "Sets"})
        expect(screen.getByRole("option", {selected: true}).textContent).toBe(translator().country("pw"))
        await userEvent.selectOptions(picker, "pack.void")
        expect(onChoose).toHaveBeenCalledWith("pack.void")
        rerender(<SetPicker products={products} selected="pack.void" onChoose={onChoose}/>)
        expect(screen.getByRole("option", {selected: true}).textContent).toBe("حزمة Void")
        expect(picker.parentElement?.querySelector(".country-flag")).toBeNull()
        expect(picker.parentElement?.querySelector(".cosmetic-emote.cosmetic-void")).toBeTruthy()
        rerender(<SetPicker products={["pack.pw", "pack.void"]} selected="pack.pw" onChoose={onChoose}/>)
        expect(button("حزمة Void").querySelector(".cosmetic-emote.cosmetic-void")).toBeTruthy()
        expect(button(translator().country("pw")).querySelector(".country-flag")).toBeTruthy()
        rerender(<SetPicker products={["pack.pw"]} selected="pack.pw" onChoose={onChoose}/>)
        expect(screen.queryByRole("combobox")).toBeNull()
        expect(screen.queryByRole("group", {name: "Sets"})).toBeNull()
    })

    it("opens on the specific frame a visitor saw in a country set", () => {
        const onPreview = vi.fn()
        const onIntent = vi.fn()
        setup({selectedProductId: pack.productId, initialItemId: "frame.pl", onPreview, onIntent})
        expect(preview().getAttribute("data-item")).toBe("frame.pl")
        click("Chat emotes")
        expect(onPreview).toHaveBeenCalledWith("emotes.pl")
        click("Buy for €5.00")
        expect(onIntent).toHaveBeenCalledWith(pack.productId)
        expect(consent().checked).toBe(false)
    })

    it("opens an owned item directly even after its offer has ended", () => {
        setup({catalog: [solar], initialItemId: "frame.26", initialInventory: true, ownedItemIds: supporter.itemIds})
        expect(preview().getAttribute("data-item")).toBe("frame.26")
        expect(button("Equip")).toBeTruthy()
        expect(screen.queryByText(/Buy for/)).toBeNull()
    })

    it("keeps product selection controlled and tries on the real map tag with the same identity", async () => {
        const {props, update} = setup()
        const user = userEvent.setup()
        const map = button("Map")
        expect(button("Profile").getAttribute("aria-pressed")).toBe("true")
        expect(map.getAttribute("aria-pressed")).toBe("false")
        map.focus()
        await user.keyboard("{Enter}")
        expect(document.activeElement).toBe(map)
        expect(map.getAttribute("aria-pressed")).toBe("true")
        expect(button("Profile").getAttribute("aria-pressed")).toBe("false")
        expect(preview().getAttribute("data-size")).toBe("tag")
        expect(preview().textContent).toBe("FlagميرَاDefender")
        click(/Polar ice/)
        expect(props.onSelect).toHaveBeenCalledWith(ice.productId)
        expect(preview().getAttribute("data-item")).toBe(solar.productId)
        update({selectedProductId: ice.productId})
        expect(preview().getAttribute("data-item")).toBe(ice.productId)
        expect(preview().getAttribute("data-size")).toBe("tag")
        click("Profile")
        expect(preview().getAttribute("data-size")).toBe("showcase")
        expect(props.onBuy).not.toHaveBeenCalled()
        expect(props.onEquip).not.toHaveBeenCalled()
    })

    it("lets a guest browse with no account data, then restores intent without paying", () => {
        const {props, update} = setup({state: "guest", ownedItemIds: solar.itemIds, equippedItemIds: solar.itemIds})
        expect(screen.getByText(/once$/).textContent).toBe("€2.99 once")
        expect(screen.queryByRole("checkbox")).toBeNull()
        click("Sign in to buy")
        expect(props.onSignIn).toHaveBeenCalledWith(solar.productId)
        update({state: "ready", ownedItemIds: [], equippedItemIds: []})
        expect(button("Buy for €2.99")).toBeTruthy()
        expect(props.onBuy).not.toHaveBeenCalled()
    })

    it("hides unsupported offers and withholds checkout when the server price is unusable", () => {
        const {props, update} = setup({catalog: [{...solar, amount: 0}]})
        expect(screen.getByText(/no longer available/)).toBeTruthy()
        expect(screen.queryByText(/Buy for/)).toBeNull()
        update({catalog: [{...solar, currency: ""}], busy: true})
        expect(button("Try again").disabled).toBe(true)
        update({catalog: [{...solar, itemIds: ["unrecognized"]}]})
        expect(screen.getByText(/nothing for sale/)).toBeTruthy()
        expect(props.onBuy).not.toHaveBeenCalled()
    })

    it("opens a frame or an emote pack directly and keeps My items private for guests", () => {
        const {props, update} = setup({state: "guest", catalog: [orbit, rivals], selectedProductId: orbit.productId})
        expect(preview().getAttribute("data-item")).toBe("frame.orbit")
        click("Emotes")
        expect(props.onSelect).toHaveBeenCalledWith(rivals.productId)
        update({selectedProductId: rivals.productId})
        expect(preview().getAttribute("data-item")).toBe("emotes.rivals")
        click("My items")
        expect(screen.queryByRole("img")).toBeNull()
        click("Sign in")
        expect(props.onSignIn).toHaveBeenCalledWith()
    })

    it.each([false, true])("links to the correct policies and confirms the mode (live %s)", liveMode => {
        setup({catalog: [{...solar, liveMode}]})
        click("Buy for €2.99")
        const name = liveMode ? /one-time purchase.*as soon as payment is confirmed/ : /No real money will be charged/
        expect(screen.getByRole("checkbox", {name})).toBe(consent())
        expect(!!screen.queryByText(/This is a test/)).toBe(!liveMode)
        for (const [name, path] of [["Terms of sale", "/sale#cosmetics"], ["Refunds", "/refunds#cosmetics"]]) {
            const link = screen.getByRole("link", {name})
            expect(link.getAttribute("href")).toBe(path)
            expect(link.getAttribute("target")).toBe("_blank")
            expect(link.getAttribute("rel")).toContain("noreferrer")
        }
    })

    it.each([false, true])("discards test consent before a real purchase (resume %s)", resume => {
        const offers = (offer: CollectionOffer) => ({
            catalog: [offer],
            orders: resume ? [{offer, state: "awaiting-payment" as const, resumable: true}] : [],
        })
        const {props, update} = setup(offers(solar))
        const start = resume ? "Return to checkout" : "Buy for €2.99"
        click(start)
        fireEvent.click(consent())
        update(offers({...solar, liveMode: true}))
        expect(screen.queryByRole("checkbox")).toBeNull()
        expect(props.onBuy).not.toHaveBeenCalled()
        click(start)
        expect(consent().checked).toBe(false)
        expect(button("Pay €2.99").disabled).toBe(true)
        fireEvent.click(consent())
        click("Pay €2.99")
        expect(props.onBuy).toHaveBeenCalledOnce()
        expect(props.onBuy).toHaveBeenCalledWith({
            productId: solar.productId, liveMode: true, amount: 299, currency: "eur", startsNow: true,
        }, expect.any(Function))
    })

    it("requires fresh consent for each offer and dispatches a single explicit checkout", async () => {
        const {props, update} = setup()
        const user = userEvent.setup()
        click("Buy for €2.99")
        expect(consent()).toBe(document.activeElement)
        expect(button("Pay €2.99").disabled).toBe(true)
        await user.keyboard(" ")
        expect(button("Pay €2.99").disabled).toBe(false)
        update({catalog: [{...solar, amount: 840}]})
        click("Buy for €8.40")
        expect(consent().checked).toBe(false)
        fireEvent.click(consent())
        update({catalog: [ice], selectedProductId: ice.productId})
        click("Buy for €2.99")
        expect(consent().checked).toBe(false)
        fireEvent.click(consent())
        click("Back")
        click("Buy for €2.99")
        expect(consent().checked).toBe(false)
        fireEvent.click(consent())
        await user.dblClick(button("Pay €2.99"))
        expect(props.onBuy).toHaveBeenCalledTimes(1)
        expect(props.onBuy).toHaveBeenCalledWith({
            productId: ice.productId, liveMode: false, amount: 299, currency: "eur", startsNow: true,
        }, expect.any(Function))
        expect(button("Pay €2.99").disabled).toBe(true)
        expect(screen.queryByText("Added to your collection!")).toBeNull()
    })

    it("browses sets, previews every server piece, and equips and removes one item only after a read", () => {
        const {props, update} = setup()
        click("Sets")
        expect(props.onSelect).toHaveBeenCalledWith(pack.productId)
        update({selectedProductId: pack.productId})
        const choices = within(screen.getByRole("group", {name: "Try on each piece"}))
        expect(choices.getAllByRole("button")).toEqual(["Frame", "Chat emotes", "Capture effect"]
            .map(name => choices.getByRole("button", {name})))
        expect(screen.getByText(/Includes Frame, Chat emotes,? and Capture effect/)).toBeTruthy()
        click("Frame")
        expect(preview().getAttribute("data-item")).toBe("frame.pl")
        click("Map")
        expect(preview().getAttribute("data-size")).toBe("tag")
        expect(button("Buy for €5.00")).toBeTruthy()
        update({orders: [{offer: pack, state: "confirmed"}]})
        expect(screen.queryByText("Added to your collection!")).toBeNull()
        expect(screen.queryByText("Equip")).toBeNull()
        update({ownedItemIds: pack.itemIds})
        expect(screen.getByText("Added to your collection!")).toBeTruthy()
        click("Equip Frame")
        expect(props.onEquip).toHaveBeenCalledWith("frame.pl")
        expect(screen.queryByText("Unequip Frame")).toBeNull()
        update({equippedItemIds: ["frame.pl"]})
        click("Unequip Frame")
        expect(props.onUnequip).toHaveBeenCalledWith("frame.pl")
        click(/Chat emotes Owned/)
        click("Equip Chat emotes")
        expect(props.onEquip).toHaveBeenLastCalledWith("emotes.pl")
        update({equippedItemIds: pack.itemIds})
        click("Unequip Chat emotes")
        expect(props.onUnequip).toHaveBeenLastCalledWith("emotes.pl")
        click("Capture effect Equipped")
        click("Unequip Capture effect")
        expect(props.onUnequip).toHaveBeenLastCalledWith("effect.pl")
        update({equippedItemIds: ["frame.pl", "emotes.pl"]})
        click("Equip Capture effect")
        expect(props.onEquip).toHaveBeenLastCalledWith("effect.pl")
        expect(props.onBuy).not.toHaveBeenCalled()
    })

    it("discovers an owned effect after the set leaves the catalog", () => {
        const {props} = setup({catalog: [], ownedItemIds: palau.itemIds, initialItemId: "effect.pw"})
        expect(screen.getByRole("heading").textContent).toBe("Moonlit lagoon")
        click("Replay")
        expect(props.onEquip).not.toHaveBeenCalled()
        click("Equip")
        expect(props.onEquip).toHaveBeenCalledWith("effect.pw")
        expect(screen.queryByText(/Buy for/)).toBeNull()
    })

    it("keeps owned pieces wearable after the catalog closes, even without an earned title", () => {
        const {props} = setup({catalog: [], ownedItemIds: supporter.itemIds,
            player: {displayName: "Mira", flag: <span>Flag</span>}})
        expect(preview().textContent).toBe("FlagMira")
        click(/Season 26 frame/)
        click("Equip")
        expect(props.onEquip).toHaveBeenCalledWith("frame.26")
        expect(screen.queryByText(/Buy for/)).toBeNull()
    })

    it("distinguishes a seasonal sale from lasting ownership and localizes the end and minor units", () => {
        speak(new Translator("ar", {}, "ar-EG"))
        const endsAt = Date.UTC(2027, 0, 15, 20)
        const {update} = setup({selectedProductId: supporter.productId,
            catalog: [{...supporter, amount: 475, currency: "jpy", endsAt}]})
        const price = translator().number(475, {style: "currency", currency: "jpy"})
        expect(screen.getByRole("button", {name: /Buy for/}).textContent).toContain(price)
        const date = translator().dateTime(endsAt, {dateStyle: "medium", timeStyle: "short"})
        expect(screen.getByText(/Keep it after the season ends/).textContent).toContain(date)
        update({catalog: [supporter]})
        expect(screen.getByText(/Only on sale this season/)).toBeTruthy()
        update({selectedProductId: pack.productId, catalog: [{...pack, endsAt}]})
        expect(screen.queryByText(/season ends/)).toBeNull()
        expect(screen.getByText("Yours to keep")).toBeTruthy()
    })

    it("does not offer an overlapping set, even while another order is still pending", () => {
        const {props, update} = setup({selectedProductId: pack.productId, initialItemId: "emotes.pl", ownedItemIds: ["frame.pl"]})
        expect(screen.getByText(/already own part/)).toBeTruthy()
        expect(screen.queryByText(/Buy for/)).toBeNull()
        const frame = {...solar, productId: "frame.pl", itemIds: ["frame.pl"]}
        update({ownedItemIds: [], orders: [{offer: frame, state: "awaiting-payment"}]})
        expect(screen.getByText(/another checkout/)).toBeTruthy()
        click("Check status")
        expect(props.onRetry).toHaveBeenCalledOnce()
        expect(props.onBuy).not.toHaveBeenCalled()
    })

    it.each(["awaiting-payment", "refunded", "failed", "expired"] as const)(
        "keeps %s distinct from ownership, including an off-sale order", state => {
            const {props} = setup({catalog: [], orders: [{offer: solar, state}],
                ownedItemIds: state === "refunded" ? solar.itemIds : []})
            expect(screen.getByRole("status")).toBeTruthy()
            expect(screen.queryByText("Added to your collection!")).toBeNull()
            expect(screen.queryByText("Equip")).toBeNull()
            expect(screen.queryByText(/Buy for/)).toBeNull()
            click("Check status")
            expect(props.onRetry).toHaveBeenCalledOnce()
            expect(props.onBuy).not.toHaveBeenCalled()
        })

    it("handles loading, read failure, missing selection, and an empty collection", () => {
        const {props, update} = setup({state: "loading"})
        expect(screen.getByRole("status").textContent).toBe("Loading…")
        update({state: "error"})
        expect(screen.getByRole("alert")).toBeTruthy()
        click("Try again")
        expect(props.onRetry).toHaveBeenCalledOnce()
        update({state: "ready", selectedProductId: "gone"})
        expect(screen.getByText(/no longer available/)).toBeTruthy()
        expect(screen.queryByText(/Buy for/)).toBeNull()
        click("My items")
        expect(screen.getByText(/collection is empty/)).toBeTruthy()
        click("Browse the collection")
        expect(props.onSelect).toHaveBeenCalledWith(solar.productId)
        update({catalog: []})
        expect(screen.getByText(/nothing for sale/)).toBeTruthy()
    })
})
