import type {CSSProperties, ReactNode} from "react"
import {Plan, PlanPrice, Sale, salePriceOf, bestValueOf} from "../../domain/shop.ts"
import {t} from "../../i18n/page.ts"
import {CheckIcon} from "@clickplanet/ui/icons.tsx"
import {ShekelAmount} from "../wallet/ShekelAmount.tsx"
import type {ShekelPlan} from "./flagOffers.ts"
import Money from "./Money.tsx"
import {cadenceOf, perDayLine, planName, saleCadenceOf, savingLine} from "./prices.ts"
import "./Shop.css"

type Choice = {
    picked: Plan
    onPick: (plan: Plan) => void
    disabled?: boolean
}

export type PlanCardsProps = Choice & {
    plans: readonly PlanPrice[]
    // While one runs: each card's price crossed out, the sale's under it.
    sale?: Sale
}

function Card({plan, best, picked, onPick, disabled, children}: Choice & {plan: Plan, best?: Plan, children: ReactNode}) {
    const chosen = plan === picked
    const classes = ["shop-plan panel-box", plan === best && "shop-plan--best", chosen && "shop-plan--picked panel-box-picked"]
    return <button type="button"
                   role="radio"
                   aria-checked={chosen}
                   disabled={disabled}
                   className={classes.filter(Boolean).join(" ")}
                   onClick={() => onPick(plan)}>
        {plan === best && <span className="shop-plan-ribbon">{t("shop.bestValue")}</span>}
        <span className="shop-plan-name panel-box-name">{planName(plan)}</span>
        {children}
        <span className="shop-plan-radio">{chosen && <CheckIcon size={14}/>}</span>
    </button>
}

// A single, whole-token price for each term. No rate comparison against recurring plans.
// The longest word of the plan names, in characters: the cards size their names so that word fits on one line.
function nameFit(plans: readonly Plan[]): CSSProperties {
    const longest = Math.max(...plans.flatMap(plan => planName(plan).split(/\s+/)).map(word => [...word].length))
    return {"--name-chars": longest} as CSSProperties
}

export function ShekelPlanCards({plans, ...choice}: Choice & {plans: readonly ShekelPlan[]}) {
    return <div className="shop-plans shop-plans--shekels" role="radiogroup" aria-label={t("shop.plans")}
                style={nameFit(plans.map(({plan}) => plan))}>
        {plans.map(({plan, cost}) => <Card key={plan} plan={plan} {...choice}>
            <ShekelAmount amount={cost}/>
            <span className="shop-plan-cadence">{t("shop.cadence.once")}</span>
        </Card>)}
    </div>
}

// The plans side by side, each priced by the day against the others, the cheapest by the day marked the best value.
export default function PlanCards({plans, sale, ...choice}: PlanCardsProps) {
    const charges = sale ? plans.map((price) => salePriceOf(price, sale)) : plans
    const best = bestValueOf(charges)

    return <div className={sale ? "shop-plans shop-plans--sale" : "shop-plans"} role="radiogroup" aria-label={t("shop.plans")}
                style={nameFit(plans.map(({plan}) => plan))}>
        {plans.map((price, index) => {
            const paid = charges[index]
            return <Card key={price.plan} plan={price.plan} best={best} {...choice}>
                {sale && <Money price={price} className="shop-plan-was" struck/>}
                <Money price={paid} className="shop-plan-amount"/>
                <span className="shop-plan-cadence">{sale ? saleCadenceOf(price) : cadenceOf(price)}</span>
                <span className="shop-plan-deal">
                    {sale && <span className="shop-plan-saving">{savingLine(sale.percentOff)}</span>}
                    <span className="shop-plan-daily">{perDayLine(paid)}</span>
                </span>
            </Card>
        })}
    </div>
}
