import type {Clash} from "../../backends/clashes.ts"
import {t} from "../../i18n/page.ts"

export default function ClashTestChip({clash}: {clash: Pick<Clash, "test">}) {
    if (!clash.test) return null
    return <span className="chip clash-test-chip">{t("clashes.test")}</span>
}
