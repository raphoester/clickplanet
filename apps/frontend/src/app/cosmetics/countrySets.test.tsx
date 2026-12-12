// @vitest-environment jsdom
import {cleanup, render, renderHook} from "@testing-library/react"
import {afterEach, expect, it} from "vitest"
import {MAX_TEXT_LENGTH} from "../../backends/chat.ts"
import {FakeCosmetics} from "../../backends/fakeCosmetics.ts"
import {t} from "../../i18n/page.ts"
import {useEmotePack} from "../chat/emotePack.ts"
import {emoteByText, emotePacks, poland} from "../chat/emotes.ts"
import {knownItem, nameOf, supported} from "./collection/catalog.ts"
import {countrySets} from "./countrySets.ts"
import {renderArt} from "./renderArt.tsx"
import {useWornIdentity} from "./useWornIdentity.ts"
import {useWorn} from "./wornStore.ts"

afterEach(() => {
    cleanup()
    useWorn.getState().serve()
})

it("offers the Poland frame and emotes together for €4.00", () => {
    const {pack, frame, emotes} = countrySets.pl
    const fake = new FakeCosmetics(() => undefined, "", {number: 1, bookId: "season-1", startsAt: 0, endsAt: 1})
    const offer = fake.offers.find(offer => offer.productId === pack.id)!
    expect([pack.id, frame.id, emotes.id]).toEqual(["pack.pl", "frame.pl", "emotes.pl"])
    expect(offer).toMatchObject({country: "pl", amount: 400, currency: "eur"})
    expect(offer.items).toEqual([
        {slot: "frame", itemId: frame.id},
        {slot: "emotes", itemId: emotes.id},
    ])
    expect([pack, frame, emotes].map(piece => nameOf(piece.id))).toEqual([
        "Poland set", "Poland frame", "Poland emotes",
    ])
    expect(poland.id).toBe(emotes.id)
})

it.each(Object.values(countrySets))("wears one $pack.id frame on the map and profile alongside four chat emotes", set => {
    const {pack, frame, emotes, finish} = set
    const worn = {frame: frame.id, emotes: emotes.id}
    expect(knownItem(pack.id)).toBe(false)
    expect(supported({productId: pack.id, itemIds: Object.values(worn), amount: 100, liveMode: false, currency: "eur"})).toBe(true)
    for (const piece of [pack, frame, emotes]) expect(nameOf(piece.id)).toBe(t(piece.name))

    useWorn.getState().learn("ana", worn)
    const {result} = renderHook(() => ({...useWornIdentity("ana"), emotes: useEmotePack("ana")}))
    expect(result.current).toStrictEqual({...worn, badge: undefined})

    const player = {displayName: "Ana", flag: null}
    const {container} = render(<>
        {renderArt({player, itemId: frame.id, size: "tag"})}
        {renderArt({player, itemId: frame.id, size: "showcase"})}
        {renderArt({player, itemId: emotes.id, size: "showcase"})}
    </>)
    for (const selector of [".player-tag .cosmetic-trim", ".cosmetic-showcase .cosmetic-illustration"]) {
        const art = container.querySelectorAll(selector)
        expect(art).toHaveLength(1)
        expect(art[0].classList.contains(`cosmetic-${finish}`)).toBe(true)
        expect(art[0].querySelector("svg path")).not.toBeNull()
    }
    expect(container.querySelectorAll(`svg.cosmetic-emote.cosmetic-${finish}`)).toHaveLength(4)
    expect(emotePacks.find(pack => pack.id === emotes.id)?.emotes.map(emote => emote.text)).toEqual(emotes.lines)
})

it("round-trips each moderated line to exactly one pack and reaction, including Rivals", () => {
    expect(emoteByText.size).toBe(emotePacks.length * 4)
    for (const {id, emotes} of emotePacks) {
        expect(emotes).toHaveLength(4)
        emotes.forEach(({text}, reaction) => {
            expect(text).toMatch(/^\[[^[\]\r\n]+\]$/)
            expect(Array.from(text).length).toBeLessThanOrEqual(MAX_TEXT_LENGTH)
            expect(emoteByText.get(text)).toMatchObject({design: id, reaction})
        })
    }
})

it("rejects offers for unregistered products or items", () => {
    const offer = {productId: "pack.pl", itemIds: ["frame.pl"], amount: 100, liveMode: false, currency: "eur"}
    expect(supported({...offer, productId: "pack.unknown"})).toBe(false)
    for (const id of ["pack.pl", "nameplate.unknown", "frame.unknown", "emotes.unknown", "toString"]) {
        expect(supported({...offer, itemIds: [id]})).toBe(false)
    }
})

it.each([
    {frame: "frame.unknown", emotes: "emotes.unknown", badge: "badge.unknown"},
    {frame: "emotes.pl", emotes: "frame.pl", badge: "frame.pl"},
])("ignores unregistered or misplaced pieces in %o", worn => {
    useWorn.getState().learn("ana", worn)
    const {result} = renderHook(() => ({...useWornIdentity("ana"), emotes: useEmotePack("ana")}))
    expect(result.current).toStrictEqual({frame: undefined, badge: undefined, emotes: undefined})
})
