import {ReactNode, useEffect, useId, useRef, useState} from "react"
import {BackIcon, CloseIcon} from "@clickplanet/ui/icons.tsx"
import ScrollArea from "@clickplanet/ui/ScrollArea.tsx"
import {useEscape} from "@clickplanet/ui/useDialog.ts"
import {usePanelSound} from "../sound/interfaceSounds.ts"
import {useScreen} from "./screenStore.ts"
import {useLandscape} from "../compact.ts"
import {useEdge} from "../components/useEdge.ts"
import {useFitText} from "./useFitText.ts"
import {t} from "../../i18n/page.ts"
import "./Sheet.css"

export type SheetProps = {
    title: ReactNode
    head?: ReactNode
    // A step inside the place (the country picker): its Back sits on the Close row and Escape walks back to the place.
    back?: () => void
    className?: string
    onClose: () => void
    children: ReactNode
}

const TITLE_STEPS = ["sheet-title--l", "sheet-title--wrap"] as const

// Where a sideways sheet ends, a drawer down the left: the globe's arrows keep clear of it, as of the desktop menu
// (Menu's MENU_RIGHT). An upright sheet is at the bottom and publishes none.
export const SHEET_RIGHT = "--sheet-right"

export default function Sheet(props: SheetProps) {
    const title = useRef<HTMLHeadingElement>(null)
    const titleId = useId()
    const transition = useScreen((screen) => screen.tabTransition)
    const landscape = useLandscape()
    const [shell, setShell] = useState<HTMLElement | null>(null)
    useEdge(landscape ? shell : null, SHEET_RIGHT, "right")

    const stepped = props.back !== undefined
    useEffect(() => {
        title.current?.focus()
    }, [stepped])

    useFitText(title, TITLE_STEPS)
    useEscape(props.back ?? props.onClose)
    usePanelSound()

    return <section className={props.className ? `sheet panel ${props.className}` : "sheet panel"}
                    data-tab={transition}
                    ref={setShell}
                    aria-labelledby={titleId}>
        <div className="sheet-head">
            <div className="sheet-title-row">
                {props.back && <button type="button"
                                       className="icon-button"
                                       aria-label={t("common.back")}
                                       onClick={props.back}>
                    <BackIcon/>
                </button>}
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
