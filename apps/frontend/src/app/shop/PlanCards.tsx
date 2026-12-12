import {Plan, PlanPrice, Sale, salePriceOf, bestValueOf} from "../../domain/shop.ts"
import {t} from "../../i18n/page.ts"
import {CheckIcon} from "@clickplanet/ui/icons.tsx"
import Money from "./Money.tsx"
import {cadenceOf, perDayLine, planName, saleCadenceOf, savingLine} from "./prices.ts"
import "./Shop.css"

export type PlanCardsProps = {
    plans: readonly PlanPrice[]
    // While one runs: each card's price crossed out, the sale's under it.
    sale?: Sale
    picked: Plan
    onPick: (plan: Plan) => void
    disabled?: boolean
}

// The plans side by side, each priced by the day against the others, the cheapest by the day marked the best value.
export default function PlanCards({plans, sale, picked, onPick, disabled}: PlanCardsProps) {
    const charges = sale ? plans.map((price) => salePriceOf(price, sale)) : plans
    const best = bestValueOf(charges)

    return <div className={sale ? "shop-plans shop-plans--sale" : "shop-plans"} role="radiogroup" aria-label={t("shop.plans")}>
        {plans.map((price, index) => {
            const chosen = price.plan === picked
            const paid = charges[index]
            const classes = ["shop-plan", price.plan === best && "shop-plan--best", chosen && "shop-plan--picked"]
            return <button key={price.plan}
                           type="button"
                           role="radio"
                           aria-checked={chosen}
                           disabled={disabled}
                           className={classes.filter(Boolean).join(" ")}
                           onClick={() => onPick(price.plan)}>
                {price.plan === best && <span className="shop-plan-ribbon">{t("shop.bestValue")}</span>}
                <span className="shop-plan-name">{planName(price.plan)}</span>
                {sale && <Money price={price} className="shop-plan-was" struck/>}
                <Money price={paid} className="shop-plan-amount"/>
                <span className="shop-plan-cadence">{sale ? saleCadenceOf(price) : cadenceOf(price)}</span>
                <span className="shop-plan-deal">
                    {sale && <span className="shop-plan-saving">{savingLine(sale.percentOff)}</span>}
                    <span className="shop-plan-daily">{perDayLine(paid)}</span>
                </span>
                <span className="shop-plan-radio">{chosen && <CheckIcon size={14}/>}</span>
            </button>
        })}
    </div>
}
