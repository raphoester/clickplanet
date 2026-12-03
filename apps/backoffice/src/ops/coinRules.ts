import {CoinsAdmin} from "../clients.ts"
import {Change} from "../components/Changes.tsx"
import {CoinRate, FlagTimeSale, MissionCoins, Offer, Rules} from "../gen/grpc/coins/v1/rules_pb.ts"
import {BonusKind} from "../gen/grpc/planet/v1/planet_pb.ts"

// What each kind of mission pays in coins once done, floor(goal × coins / per), and the items on sale for coins: one
// document, saved whole. The mission itself, and its XP, are the missions module's; the charges, planet's; the streak
// freezes, progression's.

// MissionCoins' rates, by their protojson names.
export type Kind = {[K in keyof MissionCoins]-?: MissionCoins[K] extends CoinRate | undefined ? K : never}[keyof MissionCoins]

// One per missions.v1.MissionKind, in its order: a test fails when coins.v1.MissionCoins gains one the form does not
// name.
export const KINDS: {kind: Kind, label: string, unit: string}[] = [
    {kind: "takeFor", label: "Take tiles for a country", unit: "tiles"},
    {kind: "takeFrom", label: "Take a country's tiles", unit: "tiles"},
    {kind: "takeIn", label: "Take tiles on a country's land", unit: "tiles"},
    {kind: "takeFromIn", label: "Take a country's tiles on another's land", unit: "tiles"},
    {kind: "catchBoxes", label: "Catch boxes", unit: "boxes"},
    {kind: "answerQuizzes", label: "Answer quizzes", unit: "right answers"},
    {kind: "bombIn", label: "Bomb a country's land", unit: "bombs"},
    {kind: "shieldTiles", label: "Shield tiles", unit: "tiles"},
    {kind: "fortifyTiles", label: "Fortify tiles", unit: "tiles"},
]

export const COINS = "Coins, 0 is XP only"

export function perLabel(unit: string): string {
    return `Per, ${unit}`
}

// Each kind's coins and per, as typed.
export type Draft = Record<Kind, {coins: string, per: string}>

export function draftOf(rules: Rules | undefined): Draft {
    const missions = rules?.missions ?? new MissionCoins()
    return Object.fromEntries(KINDS.map(({kind}) => [kind, {
        coins: String(missions[kind]?.coins ?? 0), per: String(missions[kind]?.per ?? 0),
    }])) as Draft
}

// The first value left empty or not whole, by its kind and label. The server checks the rest, and says each.
export function flawOf(draft: Draft): string | undefined {
    for (const {kind, label, unit} of KINDS) {
        if (!whole(draft[kind].coins)) return `${label} · ${COINS}: a whole number.`
        if (!whole(draft[kind].per)) return `${label} · ${perLabel(unit)}: a whole number.`
    }
    return undefined
}

function whole(typed: string): boolean {
    return /^\d+$/.test(typed.trim())
}

export function changesOf(kept: Draft, draft: Draft): Change[] {
    return KINDS.flatMap(({kind, label, unit}) => [
        {label: `${label} · ${COINS}`, before: kept[kind].coins, after: draft[kind].coins.trim()},
        {label: `${label} · ${perLabel(unit)}`, before: kept[kind].per, after: draft[kind].per.trim()},
    ]).filter(change => change.before !== change.after)
}

// One per planet.v1.BonusKind but UNSPECIFIED, in the ladder's order: a test fails when planet gains one the form does
// not name.
export const CHARGES: {kind: BonusKind, label: string}[] = [
    {kind: BonusKind.REFILL, label: "Refill"},
    {kind: BonusKind.SPREAD_CLICKS, label: "Spread clicks"},
    {kind: BonusKind.SHIELDS, label: "Shields"},
    {kind: BonusKind.ENCLOSE_CLICKS, label: "Enclose clicks"},
    {kind: BonusKind.BOMB, label: "Bomb"},
    {kind: BonusKind.VIRUS, label: "Virus"},
    {kind: BonusKind.MINE, label: "Mine"},
    {kind: BonusKind.TRAP, label: "Trap"},
    {kind: BonusKind.RALLY, label: "Rally"},
]

export function chargeLabel(kind: BonusKind): string {
    return CHARGES.find(charge => charge.kind === kind)?.label ?? `Kind ${kind}`
}

// What an offer sells: charges of a kind, or streak freezes.
export type Item = {case: "charges", kind: BonusKind} | {case: "streakFreezes"}

// Every item an offer can sell, as the form's list names it: the charges in the ladder's order, then the freeze.
export const ITEMS: {item: Item, value: string, label: string}[] = [
    ...CHARGES.map(({kind, label}) => ({item: {case: "charges" as const, kind}, value: `charges:${kind}`, label})),
    {item: {case: "streakFreezes"}, value: "streakFreezes", label: "Streak freeze"},
]

export function itemValue(item: Item): string {
    return item.case === "charges" ? `charges:${item.kind}` : item.case
}

export function itemOf(value: string): Item {
    return ITEMS.find(choice => choice.value === value)?.item ?? ITEMS[0].item
}

export function itemLabel(item: Item): string {
    return item.case === "charges" ? chargeLabel(item.kind) : "Streak freeze"
}

// The offers on sale, in the page's order, as typed. An offer of no item, or one the form does not know, is left out:
// the server refuses to keep one.
export type OfferDraft = {item: Item, quantity: string, price: string}

export function offersOf(rules: Rules | undefined): OfferDraft[] {
    return (rules?.offers ?? []).flatMap(draftsOf)
}

// The offer as typed: none for an offer of no item.
export function draftsOf(offer: Offer): OfferDraft[] {
    const price = String(offer.price)
    switch (offer.item.case) {
        case "charges":
            return [{item: {case: "charges", kind: offer.item.value.kind}, quantity: String(offer.item.value.quantity), price}]
        case "streakFreezes":
            return [{item: {case: "streakFreezes"}, quantity: String(offer.item.value.quantity), price}]
        case undefined:
            return []
    }
}

export function offerWords(offer: OfferDraft): string {
    return `${offer.quantity.trim()} × ${itemLabel(offer.item)} for ${offer.price.trim()} coins`
}

// The first offer whose quantity or price is not a whole number above 0. The server checks the rest, and says each.
export function offerFlawOf(offers: OfferDraft[]): string | undefined {
    for (const [i, offer] of offers.entries()) {
        if (!above0(offer.quantity)) return `Offer ${i + 1} · Quantity: a whole number above 0.`
        if (!above0(offer.price)) return `Offer ${i + 1} · Price: a whole number above 0.`
    }
    return undefined
}

function above0(typed: string): boolean {
    return whole(typed) && Number(typed) > 0
}

export function offerChangesOf(kept: OfferDraft[], draft: OfferDraft[]): Change[] {
    const before = kept.map(offerWords).join("; ")
    const after = draft.map(offerWords).join("; ")
    return before === after ? [] : [{label: "Offers", before: before || "none", after: after || "none"}]
}

// The flag time on sale is not edited here: it goes back as it was read, so a save keeps it.
export function rulesOf(draft: Draft, offers: OfferDraft[], flagTime: FlagTimeSale | undefined): Rules {
    return new Rules({
        flagTime,
        missions: new MissionCoins(Object.fromEntries(KINDS.map(({kind}) => [kind, new CoinRate({
            coins: Number(draft[kind].coins), per: Number(draft[kind].per),
        })]))),
        offers: offers.map(offerOf),
    })
}

function offerOf({item, quantity, price}: OfferDraft): Offer {
    const typed = {quantity: Number(quantity), price: BigInt(price.trim())}
    switch (item.case) {
        case "charges":
            return new Offer({item: {case: "charges", value: {kind: item.kind, quantity: typed.quantity}}, price: typed.price})
        case "streakFreezes":
            return new Offer({item: {case: "streakFreezes", value: {quantity: typed.quantity}}, price: typed.price})
    }
}

export async function saveRules(
    coins: CoinsAdmin, draft: Draft, offers: OfferDraft[], flagTime: FlagTimeSale | undefined,
): Promise<void> {
    await coins.saveRules({rules: rulesOf(draft, offers, flagTime)})
}
