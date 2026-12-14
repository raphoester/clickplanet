import {ReactNode, useEffect, useId, useRef} from "react"
import {CloseIcon} from "@clickplanet/ui/icons.tsx"
import ScrollArea from "@clickplanet/ui/ScrollArea.tsx"
import {useEscape} from "@clickplanet/ui/useDialog.ts"
import {usePanelSound} from "../sound/interfaceSounds.ts"
import {useScreen} from "./screenStore.ts"
import {useFitText} from "./useFitText.ts"
import {t} from "../../i18n/page.ts"
import "./Sheet.css"

export type SheetProps = {
    title: ReactNode
    head?: ReactNode
    className?: string
    onClose: () => void
    children: ReactNode
}

const TITLE_STEPS = ["sheet-title--l", "sheet-title--wrap"] as const

export default function Sheet(props: SheetProps) {
    const title = useRef<HTMLHeadingElement>(null)
    const titleId = useId()
    const transition = useScreen((screen) => screen.tabTransition)

    useEffect(() => {
        title.current?.focus()
    }, [])

    useFitText(title, TITLE_STEPS)
    useEscape(props.onClose)
    usePanelSound()

    return <section className={props.className ? `sheet panel ${props.className}` : "sheet panel"}
                    data-tab={transition}
                    aria-labelledby={titleId}>
        <div className="sheet-head">
            <div className="sheet-title-row">
                <h2 className={props.head ? "sheet-title sr-only" : "sheet-title"}
                    id={titleId}
                    ref={title}
                    tabIndex={-1}>
                    {props.title}
                </h2>
                {props.head}
                <button type="button"
                        className="icon-button sheet-close"
                        aria-label={t("common.close")}
                        onClick={props.onClose}>
                    <CloseIcon/>
                </button>
            </div>
        </div>
        <ScrollArea className="sheet-body">
            {props.children}
        </ScrollArea>
    </section>
}
