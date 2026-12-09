import {useState} from "react"
import Switch from "@clickplanet/ui/Switch.tsx"
import {t} from "../../i18n/page.ts"
import {turnPushOff, turnPushOn, usePush} from "./pushStore.ts"
import {WebPush} from "./webPush.ts"

// The browser's own state: on while it holds a subscription and its permission. Nothing where push cannot work.
export default function AttackAlertsSwitch({push}: {push: WebPush}) {
    const state = usePush((store) => store.state)
    const [busy, setBusy] = useState(false)
    if (state === "unknown" || state === "unsupported") return null

    const change = (on: boolean) => {
        setBusy(true)
        const turned = on ? turnPushOn(push).then(() => {}) : turnPushOff(push)
        turned
            .catch((e: unknown) => console.error("could not change the attack alerts", e))
            .finally(() => setBusy(false))
    }

    return <li className="attack-alerts">
        <Switch label={t("settings.attackAlerts")}
                checked={state === "on"}
                disabled={busy || state === "blocked"}
                onChange={change}/>
        {state === "blocked" && <p className="attack-alerts-blocked">{t("alerts.push.blocked")}</p>}
    </li>
}
