import type {StreakRepair, TopUp} from "../../domain/wallet.ts"
import {t, translator} from "../../i18n/page.ts"
import Art from "../art/Art.tsx"
import {ShekelAmount} from "../wallet/ShekelAmount.tsx"
import {useRepair, useWallet} from "../wallet/walletStore.ts"
import "./RepairOffer.css"

export function RepairButton({repair, onOpen}: {repair: StreakRepair, onOpen?: () => void}) {
    const price = useWallet(s => s.catalog?.prices.repair)
    const busy = useWallet(s => s.busy || s.repairLoading)
    const pending = useWallet(s => s.pendingSku === "repair")
    if (!price) return null
    if (pending) return <button type="button" className="button button-secondary" disabled={busy} onClick={() => {
        useWallet.getState().retry()
        onOpen?.()
    }}>{t("collection.checkStatus")}</button>
    return <button type="button" className="button button-shekels repair-button" disabled={busy} onClick={() => {
        const wallet = useWallet.getState()
        if (wallet.repair !== repair || repair.expiresAt <= Date.now()) return
        wallet.select({sku: "repair", label: t("streak.repair.item"), repairDay: repair.lostOn})
        if (useWallet.getState().dialog) onOpen?.()
    }}>
        <span>{t("streak.repair.action", {days: translator().number(repair.days)})}</span>{" "}
        <ShekelAmount amount={price}/>
    </button>
}

export default function RepairOffer({inShop, receipt}: {inShop?: boolean, receipt?: TopUp}) {
    const repair = useRepair(!!inShop)
    const failed = useWallet(s => s.repairError)
    const loading = useWallet(s => s.repairLoading)
    const repairDay = receipt?.repairDay
    if (repairDay && loading) return <p role="status">{t("common.loading")}</p>
    if (!repair && failed) return <button type="button" className="button button-secondary"
                                          onClick={() => useWallet.getState().refreshRepair()}>
        {t("streak.repair.item")} · {t("common.retry")}
    </button>
    if (repairDay && repairDay !== repair?.lostOn) return <p role="status">{t("streak.repair.expired")}</p>
    if (!repair) return null
    return <div className="panel-box halftone repair-offer">
        <Art name="flame" size={32}/>
        <RepairButton repair={repair}/>
        {receipt?.state === "paid" && !loading && <time dateTime={new Date(repair.expiresAt).toISOString()}>
            {t("streak.repair.confirmBy", {time: translator().dateTime(repair.expiresAt, {dateStyle: "medium", timeStyle: "short"})})}
        </time>}
    </div>
}
