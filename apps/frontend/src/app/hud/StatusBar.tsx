import {ReactNode, useEffect, useRef, useState} from "react"
import CountryFlag from "../components/CountryFlag.tsx"
import {VoidMark} from "./VoidChoice.tsx"
import HomeLogo from "../components/HomeLogo.tsx"
import Art from "../art/Art.tsx"
import {useCountry} from "../countryStore.ts"
import SaleTag from "../shop/SaleTag.tsx"
import {openShopDoor} from "../shop/shopPanelStore.ts"
import {useShopDoor} from "../shop/flagOffers.ts"
import {useShopDisplay} from "../shop/useShopDisplay.ts"
import {useScreen} from "./screenStore.ts"
import {useFitText} from "./useFitText.ts"
import {t, translator} from "../../i18n/page.ts"
import "./StatusBar.css"

export const STATUS_BOTTOM = "--status-bottom"

const NAME_STEPS = ["status-bar-name--s", "status-bar-name--xs", "status-bar-name--two"] as const

export type StatusBarProps = {
    rank: number | null
    supportingVoid?: boolean
    trailing?: ReactNode
}

export default function StatusBar({rank, trailing, supportingVoid}: StatusBarProps) {
    const country = useCountry((store) => store.country)
    const [bar, setBar] = useState<HTMLElement | null>(null)
    useBarEdge(bar, rank)
    const nameRef = useRef<HTMLSpanElement>(null)
    useFitText(nameRef, NAME_STEPS, "status-bar-name--xs")
    const boardOpen = useScreen((screen) => screen.sheet === "board")
    const toggleSheet = useScreen((screen) => screen.toggleSheet)
    const {selling, promo} = useShopDoor()
    const shopDoor = useShopDisplay<HTMLSpanElement>("exposure", {entry: "menu", promo}, selling)

    const name = supportingVoid ? "Void" : translator().country(country.code)

    // Held sideways the bar is two pills over the globe, this lead and the trailing chip: see docs/screen.md.
    return <header ref={setBar} className="status-bar panel">
        <div className="status-bar-lead">
            <HomeLogo size={34} className="status-bar-logo"/>

            <button type="button"
                    className="status-bar-country"
                    aria-label={rank === null ? t("hud.countryNoRank", {country: name}) : t("hud.countryRank", {country: name, rank})}
                    aria-expanded={boardOpen}
                    onClick={() => toggleSheet("board")}>
                {supportingVoid ? <VoidMark/> : <CountryFlag code={country.code}/>}
                <span ref={nameRef} className="display status-bar-name">{name}</span>
                {rank !== null && <span className="chip chip-display status-bar-rank" aria-hidden="true">{t("board.rankNumber", {rank})}</span>}
            </button>
            {selling && <span ref={shopDoor} className="shop-door">
                <button type="button"
                        className="icon-button icon-button-gold status-bar-shop"
                        aria-label={t("menu.shop")}
                        aria-haspopup="dialog"
                        onClick={openShopDoor}>
                    <span className="shop-shine status-bar-shop-shine" aria-hidden="true"/>
                    <Art name="shop" size={28}/>
                </button>
                <SaleTag/>
            </span>}
        </div>

        {trailing}
    </header>
}

// Publishes where the bar's marks end: the bar, or the rank chip that hangs under its edge, so a line under the bar
// starts under the chip and never covers it.
function useBarEdge(bar: HTMLElement | null, rank: number | null) {
    useEffect(() => {
        if (!bar) return
        const style = document.documentElement.style
        const publish = () => {
            const box = bar.getBoundingClientRect()
            if (box.width === 0 || box.height === 0) {
                style.removeProperty(STATUS_BOTTOM)
                return
            }
            const marks = [...bar.querySelectorAll(".status-bar-rank")].map((chip) => chip.getBoundingClientRect().bottom)
            style.setProperty(STATUS_BOTTOM, `${Math.ceil(Math.max(box.bottom, ...marks))}px`)
        }
        publish()

        const sizes = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(publish)
        sizes?.observe(bar)
        for (const chip of bar.querySelectorAll(".status-bar-rank")) sizes?.observe(chip)

        return () => {
            sizes?.disconnect()
            style.removeProperty(STATUS_BOTTOM)
        }
    }, [bar, rank])
}
