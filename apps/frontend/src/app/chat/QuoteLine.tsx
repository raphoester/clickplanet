import {ChatQuote} from "../../backends/chat.ts";
import SharedQuoteLine, {QuoteLead} from "@clickplanet/ui/chat/QuoteLine.tsx";
import {QUOTE_LEADS} from "./quoteLeads.ts";
import {nameOf} from "../nameplates/nameplate.ts";
import {useNameplate} from "../nameplates/nameplatesStore.ts";
import {t, translator} from "../../i18n/page.ts";
import {rich} from "../../i18n/rich.tsx";

export default function QuoteLine({quote, lead}: {quote: ChatQuote, lead: QuoteLead}) {
    const author = nameOf(useNameplate(quote.authorAccountId))

    return <SharedQuoteLine quote={quote} lead={lead} author={author} words={{
        removed: t("chat.removed"),
        gif: t("chat.gif"),
        quote: (lead, parts) => rich(QUOTE_LEADS[lead], parts),
        locale: translator().locale,
    }}/>
}
