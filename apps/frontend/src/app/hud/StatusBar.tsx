import {ReactNode, useRef, useState} from "react"
import CountryFlag from "../components/CountryFlag.tsx"
import HomeLogo from "../components/HomeLogo.tsx"
import {ShopIcon} from "@clickplanet/ui/icons.tsx"
import {useEdge} from "../components/useEdge.ts"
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
    trailing?: ReactNode
}

export default function StatusBar({rank, trailing}: StatusBarProps) {
    const country = useCountry((store) => store.country)
    const [bar, setBar] = useState<HTMLElement | null>(null)
    useEdge(bar, STATUS_BOTTOM, "bottom")
    const nameRef = useRef<HTMLSpanElement>(null)
    useFitText(nameRef, NAME_STEPS)
    const boardOpen = useScreen((screen) => screen.sheet === "board")
    const toggleSheet = useScreen((screen) => screen.toggleSheet)
    const {selling, promo} = useShopDoor()
    const shopDoor = useShopDisplay<HTMLSpanElement>("exposure", {entry: "menu", promo}, selling)

    const name = translator().country(country.code)

    // Held sideways the bar is two pills over the globe, this lead and the trailing chip: see docs/screen.md.
    return <header ref={setBar} className="status-bar panel">
        <div className="status-bar-lead">
            <HomeLogo size={34} className="status-bar-logo"/>

            <button type="button"
                    className="status-bar-country"
                    aria-label={rank === null ? t("hud.countryNoRank", {country: name}) : t("hud.countryRank", {country: name, rank})}
                    aria-expanded={boardOpen}
                    onClick={() => toggleSheet("board")}>
                <CountryFlag code={country.code}/>
                <span ref={nameRef} className="display status-bar-name">{name}</span>
                <span className="chip chip-alert chip-display status-bar-rank" aria-hidden="true">{rank === null ? "—" : t("board.rankNumber", {rank})}</span>
            </button>
            {selling && <span ref={shopDoor} className="shop-door">
                <button type="button"
                        className="icon-button icon-button-gold status-bar-shop shop-shine"
                        aria-label={t("menu.shop")}
                        aria-haspopup="dialog"
                        onClick={openShopDoor}>
                    <ShopIcon/>
                </button>
                <SaleTag/>
            </span>}
        </div>

        {trailing}
    </header>
}
