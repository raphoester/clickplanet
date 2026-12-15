import {useId, useRef, useState} from "react"
import {ChevronIcon} from "@clickplanet/ui/icons.tsx"
import Art from "../art/Art.tsx"
import {MAX_FLAG_NAME_LENGTH} from "../../domain/flagSubmissions.ts"
import {pickedOf, type Plan, salePriceOf} from "../../domain/shop.ts"
import {t} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import type {Key} from "../../i18n/translator.ts"
import {CoinsBackend, useCoins} from "../coins/coinsStore.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import {ShekelAmount} from "../wallet/ShekelAmount.tsx"
import {pickedShekelPlan, useFlagOffers} from "./flagOffers.ts"
import FlagEmblem from "./FlagEmblem.tsx"
import FlagTimeTab from "./FlagTimeTab.tsx"
import Money from "./Money.tsx"
import ShopMove from "./ShopMove.tsx"
import {cadenceOf, saleCadenceOf} from "./prices.ts"
import {trackShop} from "./journey.ts"
import {makeFlag, useShopPanel} from "./shopPanelStore.ts"
import {useShopDisplay} from "./useShopDisplay.ts"
import {useShop} from "./shopStore.ts"
import "./FlagWorld.css"

// The length is in each sentence: a language puts it in the case its word for "for" needs.
const PRICE_LINES = {
    week: "shop.world.price.week",
    month: "shop.world.price.month",
    year: "shop.world.price.year",
} as const satisfies Record<Plan, Key>

type FlagWorldProps = {
    backend: CoinsBackend
    name: string
    onName: (name: string) => void
    onClose: () => void
}

// Starting a new flag carries the price advertised here into the existing form's plan picker. It never submits
// a picture, spends a credit or agrees to a purchase. Owners can instead open the flags they already manage.
export default function FlagWorld({backend, name, onName, onClose}: FlagWorldProps) {
    const [expanded, setExpanded] = useState(false)
    const plansId = useId()
    const {plans, shekels, sale} = useFlagOffers()
    const chosen = useShop((shop) => shop.chosen)
    const introductory = pickedShekelPlan(shekels, chosen) ?? pickedOf(plans, chosen)
    const entry = useShopPanel((panel) => panel.entry)
    const scene = useShopDisplay<HTMLFormElement>("impression", {product: "flag", entry}, !!introductory)
    const previewed = useRef(!!name.trim())
    const balance = useCoins((store) => store.balance)
    const who = useFlagSubmissions((store) => store.who)
    const owns = useFlagSubmissions(({submissions, held, credits}) => submissions.length + held.length + credits.length > 0)
    const credits = useFlagSubmissions((store) => store.credits.length)
    const canStart = who !== "nobody" && !!introductory
    const showPlans = !introductory || expanded || credits > 0

    return <>
        {introductory && <form ref={scene} className="world-stage" onSubmit={(event) => {
            event.preventDefault()
            if (!canStart) return
            onClose()
            makeFlag(name, introductory.plan, entry)
        }}>
            <div className="world-photo" aria-hidden="true">
                <img src="/static/home/globe-close.jpg" alt=""/>
            </div>
            <div className="world-scene">
                <FlagEmblem/>
                <label className="world-mark">
                    <Art name="flag" size={22}/>
                    <input type="text" autoComplete="off" dir="auto" maxLength={MAX_FLAG_NAME_LENGTH}
                           placeholder={t("shop.world.name")} aria-label={t("shop.world.name")}
                           value={name} onChange={(event) => {
                               onName(event.target.value)
                               if (previewed.current || !event.target.value.trim()) return
                               previewed.current = true
                               trackShop("preview", {entry, product: "flag"})
                           }}/>
                </label>
            </div>
            <div className="world-copy">
                <h3>{rich("shop.world.headline", {place: (words) => <em>{words}</em>})}</h3>
                <p className="world-story">{t("shop.world.story")}</p>
                <button className="button button-action world-make" type="submit" disabled={!canStart} aria-haspopup="dialog">
                    {t("shop.world.make")}
                    <svg width="20" height="20" viewBox="0 0 20 20" fill="none" stroke="currentColor"
                         strokeWidth="3" strokeLinejoin="round" strokeLinecap="round" aria-hidden="true">
                        <path d="M2 10h15m-6-6 6 6-6 6"/>
                    </svg>
                </button>
                <div className="world-policy">
                    <p className="world-price">{rich(PRICE_LINES[introductory.plan], {
                        price: <strong>{"cost" in introductory
                            ? <ShekelAmount amount={introductory.cost}/>
                            : <Money price={sale ? salePriceOf(introductory, sale) : introductory}/>}</strong>,
                        cadence: "cost" in introductory ? t("shop.cadence.once")
                            : sale ? saleCadenceOf(introductory) : cadenceOf(introductory),
                    })}</p>
                    {credits === 0 && <button type="button" className="button button-mini button-secondary world-toggle" aria-expanded={expanded}
                                              aria-controls={plansId} onClick={(event) => {
                        setExpanded(!expanded)
                        if (!expanded) {
                            const button = event.currentTarget
                            requestAnimationFrame(() => button.scrollIntoView?.({block: "start"}))
                        }
                    }}>
                        {t("shop.plans")}<ChevronIcon/>
                    </button>}
                </div>
                {!canStart && <p className="world-unavailable" role="status">{t("shop.world.noSignIn")}</p>}
            </div>
        </form>}
        {introductory && <ShopMove/>}
        {owns && <div className="world-options">
            <button type="button" className="button button-mini button-secondary" aria-haspopup="dialog"
                    onClick={() => {
                        onClose()
                        useFlagForm.getState().openShop(entry)
                    }}>
                <Art name="flag" size={20}/>
                {t("flagSubmission.founded")}
            </button>
        </div>}
        <div id={plansId} className="world-plans" hidden={!showPlans}>
            {showPlans && <FlagTimeTab backend={backend} onUse={onClose} name={name}
                                       coinOffers={balance !== undefined || who === "player"}/>}
        </div>
    </>
}
