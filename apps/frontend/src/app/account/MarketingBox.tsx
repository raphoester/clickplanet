import {useId} from "react"
import {t} from "../../i18n/page.ts"
import "./Account.css"

export type MarketingBoxProps = {
    ticked: boolean
    disabled: boolean
    onTick: (ticked: boolean) => void
}

// Beside every sign-in button, ticked. Unticked, the page says no once the sign-in lands; ticked, it writes nothing.
export default function MarketingBox({ticked, disabled, onTick}: MarketingBoxProps) {
    const id = useId()
    return <label className="account-consent" htmlFor={id}>
        <input id={id}
               className="account-check"
               type="checkbox"
               checked={ticked}
               disabled={disabled}
               onChange={(e) => onTick(e.target.checked)}/>
        <span>{t("account.marketingConsent")}</span>
    </label>
}
