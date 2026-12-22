// @vitest-environment jsdom
import {act, cleanup, render, renderHook} from "@testing-library/react"
import {afterEach, expect, it} from "vitest"
import {MAX_TEXT_LENGTH} from "../../backends/chat.ts"
import {FakeCosmetics} from "../../backends/fakeCosmetics.ts"
import {t} from "../../i18n/page.ts"
import {useEmotePack} from "../chat/emotePack.ts"
import {emoteByText, emotePacks} from "../chat/emotes.ts"
import {ChatEmote} from "../chat/Emotes.tsx"
import {knownItem, nameOf, supported} from "./collection/catalog.ts"
import {cosmeticSets} from "./cosmeticSets.ts"
import {renderArt} from "./renderArt.tsx"
import {useWornIdentity} from "./useWornIdentity.ts"
import {useWorn} from "./wornStore.ts"

afterEach(() => {
    cleanup()
    useWorn.getState().serve()
})

it.each([
    {code: "pl", theme: "Poland", effectName: "Polish eagle"},
    {code: "pw", theme: "Palau", effectName: "Moonlit lagoon"},
    {code: "void", theme: "Void", effectName: "Void pulse"},
] as const)("offers the $theme frame, emotes and effect together for €5.00", ({code, theme, effectName}) => {
    const {pack, frame, emotes, effect, country} = cosmeticSets[code]
    const fake = new FakeCosmetics(() => undefined, "", {number: 1, bookId: "season-1", startsAt: 0, endsAt: 1})
    const offer = fake.offers.find(offer => offer.productId === pack.id)!
    expect([pack.id, frame.id, emotes.id, effect.id]).toEqual([`pack.${code}`, `frame.${code}`, `emotes.${code}`, `effect.${code}`])
    expect(country).toBe(code === "void" ? undefined : code)
    expect(offer).toMatchObject({country, amount: 500, currency: "eur"})
    expect(offer.items).toEqual([
        {slot: "frame", itemId: frame.id},
        {slot: "emotes", itemId: emotes.id},
        {slot: "effect", itemId: effect.id},
    ])
    expect([pack, frame, emotes, effect].map(piece => nameOf(piece.id))).toEqual([
        `${theme} set`, `${theme} frame`, `${theme} emotes`, effectName,
    ])
})

it.each(Object.values(cosmeticSets))("wears one $pack.id frame on the map and profile alongside four chat emotes", set => {
    const {pack, frame, emotes, effect, finish} = set
    const worn = {frame: frame.id, emotes: emotes.id}
    expect(knownItem(pack.id)).toBe(false)
    const itemIds = [frame.id, emotes.id, effect.id]
    expect(supported({productId: pack.id, itemIds, amount: 100, liveMode: false, currency: "eur"})).toBe(true)
    for (const piece of [pack, frame, emotes, effect]) expect(nameOf(piece.id)).toBe(t(piece.name))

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

it.each(emotePacks)("only illustrates the four $id lines while the author wears the matching pack", ({id, emotes}) => {
    const {container, getByRole} = render(<>
        {emotes.map(emote => <ChatEmote key={emote.text} accountId="ana" emote={emote}/>)}
    </>)
    const plain = emotes.map(emote => emote.text).join("")
    expect(container.textContent).toBe(plain)
    act(() => useWorn.getState().learn("ana", {emotes: id}))
    for (const {label} of emotes) expect(getByRole("img", {name: t(label)}).querySelector("svg")).not.toBeNull()
    act(() => useWorn.getState().learn("ana", {emotes: emotePacks.find(pack => pack.id !== id)!.id}))
    expect(container.textContent).toBe(plain)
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
    for (const id of ["pack.pl", "nameplate.pw", "frame.unknown", "emotes.unknown", "effect.unknown", "toString"]) {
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
