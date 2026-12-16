import type {Allowance, ClashRules} from "../../backends/clashes.ts"
import {t, translator} from "../../i18n/page.ts"

export type DayLeft = {opens: number, joins: number}

export function leftToday(rules: Pick<ClashRules, "freeOrganised" | "freeJoined">, allowance: Allowance): DayLeft {
    return {
        opens: Math.max(0, rules.freeOrganised - allowance.organised),
        joins: Math.max(0, rules.freeJoined - allowance.joined),
    }
}

export function freeLeft(left: number, free: number): string {
    return t("clashes.freeLeft", {left: translator().number(left), free: translator().number(free)})
}
