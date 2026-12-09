import {Badge} from "./badges.ts"
import {fakeAccountId} from "./fakeAccounts.ts"
import {rankedTitle} from "./fakePresenceBackend.ts"
import {Nameplate} from "./nameplates.ts"
import {NameColor} from "./player.ts"

// The names of the fake's crowd, in turn: short ones, one too long for a tag, one written right to left, guests.
const NAMES = [
    "Lena", "TheLegendaryConquerorOfTheSevenSeas", "محمد_الفاتح", "guest_4c1d9e", "Tomás", "ひなた", "K", "wolf_pack_77",
    "Иван", "guest_b02a71",
]

const COLORS = [NameColor.PINK, NameColor.TEAL, NameColor.VIOLET, NameColor.UNSPECIFIED]

// The fake's crowd: players that click near one place, for the tags on the map (`crowd()` in the console). One account
// per name, with a nameplate and, for most, a title worn.
export class FakeCrowd {
    private readonly players = new Map<string, {nameplate: Nameplate, badge: Badge}>()

    // The crowd's accounts, grown to the count.
    public accounts(count: number): string[] {
        for (let i = this.players.size; i < count; i++) {
            const base = NAMES[i % NAMES.length]
            const name = i < NAMES.length ? base : `${base}_${Math.floor(i / NAMES.length)}`
            const guest = base.startsWith("guest_")
            this.players.set(fakeAccountId(name), {
                nameplate: {name, color: guest ? NameColor.UNSPECIFIED : COLORS[i % COLORS.length], admin: false, guest},
                // Conquest's five ranks in turn, and every fourth player wears none, as a guest does.
                badge: guest || i % 4 === 3 ? {streak: 0} : {streak: i % 9, wornTitle: rankedTitle(0, i % 5)},
            })
        }
        return [...this.players.keys()].slice(0, count)
    }

    public nameplateOf(accountId: string): Nameplate | undefined {
        return this.players.get(accountId)?.nameplate
    }

    public badgeOf(accountId: string): Badge | undefined {
        return this.players.get(accountId)?.badge
    }
}
