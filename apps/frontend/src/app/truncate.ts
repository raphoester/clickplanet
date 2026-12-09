import {truncate as cut} from "@clickplanet/ui/truncate.ts"
import {translator} from "../i18n/page.ts"

export function truncate(text: string, max: number): string {
    return cut(text, max, translator().locale)
}
