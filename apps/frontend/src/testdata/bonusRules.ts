import {BonusRules} from "../domain/bonus.ts"

export const RULES: BonusRules = {
    blastRadius: 0.03, enclosureMaxTiles: 25, spreadClicks: 8, enclosures: 3, shields: 12, tileShields: 10, toll: [],
    storageLimits: {
        shields: [13, 14, 15], spreadClicks: [9, 10, 11],
        encloseClicks: [4, 5, 6], trap: [4, 5, 6], mine: [4, 5, 6], rally: [4, 5, 6],
        refill: [2, 2, 2], bomb: [2, 2, 2], virus: [2, 2, 2],
    },
    signInRefill: false, enclosuresUnlimited: false, spreadUnlimited: false,
    refillsOff: false, shieldsOff: false, virusesOff: false, minesOff: false, trapsOff: false,
    reach: false, knockOut: false, capitalShieldsFixed: false, bombsOff: false, enclosuresOff: false, spreadOff: false, ralliesOff: false, virusInfections: 128,
    gatesOn: false, openKinds: [], refills: 1, bombs: 1, viruses: 1, mines: 3, mineRings: 2,
    rallies: 3, rallyRadius: 0.072, rallyLastsMs: 180_000, rallyCost: 0.5, traps: 3, trapClicks: 10,
    wavesOff: false, waveReach: 0.064, waveDepth: 4,
}

export const BASIC_BONUSES: BonusRules = {
    ...RULES, refillsOff: true, shieldsOff: true, virusesOff: true, minesOff: true, trapsOff: true, ralliesOff: true,
}
