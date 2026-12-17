import {t} from "../../i18n/page.ts"

export default function ClashBuyIn({count, joinDescriptionId}: {count: number, joinDescriptionId?: string}) {
    return <span className="clash-buy-in" id={joinDescriptionId}>
        <strong>{t("clashes.buyIn")} · {t("clashes.tilesBet", {count})}</strong>
        {joinDescriptionId && <span>{t("clashes.simpleHint")}</span>}
    </span>
}
