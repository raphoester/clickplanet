import {CoinsAdmin} from "../clients.ts"
import {Change} from "../components/Changes.tsx"
import {BonusOffer, CoinRate, MissionCoins, Rules} from "../gen/grpc/coins/v1/rules_pb.ts"
import {BonusKind} from "../gen/grpc/planet/v1/planet_pb.ts"

// What each kind of mission pays in coins once done, floor(goal × coins / per), and the bonuses on sale for coins: one
// document, saved whole. The mission itself, and its XP, are the missions module's; the charges, planet's.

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

// The offers on sale, in the page's order, as typed.
export type OfferDraft = {kind: BonusKind, quantity: string, price: string}

export function offersOf(rules: Rules | undefined): OfferDraft[] {
    return (rules?.bonuses ?? []).map(offer => ({
        kind: offer.kind, quantity: String(offer.quantity), price: String(offer.price),
    }))
}

export function offerWords(offer: OfferDraft): string {
    return `${offer.quantity.trim()} × ${chargeLabel(offer.kind)} for ${offer.price.trim()} coins`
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
    return before === after ? [] : [{label: "Bonuses for sale", before: before || "none", after: after || "none"}]
}

export function rulesOf(draft: Draft, offers: OfferDraft[]): Rules {
    return new Rules({
        missions: new MissionCoins(Object.fromEntries(KINDS.map(({kind}) => [kind, new CoinRate({
            coins: Number(draft[kind].coins), per: Number(draft[kind].per),
        })]))),
        bonuses: offers.map(offer => new BonusOffer({
            kind: offer.kind, quantity: Number(offer.quantity), price: BigInt(offer.price.trim()),
        })),
    })
}

export async function saveRules(coins: CoinsAdmin, draft: Draft, offers: OfferDraft[]): Promise<void> {
    await coins.saveRules({rules: rulesOf(draft, offers)})
}
