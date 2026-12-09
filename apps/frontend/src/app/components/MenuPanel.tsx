import {ReactNode, useEffect, useId, useRef} from "react";
import {BackIcon} from "@clickplanet/ui/icons.tsx";
import ScrollArea from "@clickplanet/ui/ScrollArea.tsx";
import {useEscape} from "@clickplanet/ui/useDialog.ts";
import {usePanelSound} from "../sound/interfaceSounds.ts";
import {t} from "../../i18n/page.ts";
import "./MenuPanel.css"

export type MenuPanelProps = {
    title: string;
    children: ReactNode;
    onClose: () => void;
}

export default function MenuPanel(props: MenuPanelProps) {
    const title = useRef<HTMLHeadingElement>(null)
    const titleId = useId()

    useEffect(() => {
        title.current?.focus()
    }, [])

    useEscape(props.onClose)
    usePanelSound()

    return <section className="menu-panel" aria-labelledby={titleId}>
        <div className="menu-panel-header">
            <button type="button"
                    className="icon-button"
                    aria-label={t("common.back")}
                    onClick={props.onClose}>
                <BackIcon/>
            </button>
            <h2 className="menu-panel-title" id={titleId} ref={title} tabIndex={-1}>
                {props.title}
            </h2>
        </div>
        <ScrollArea className="menu-panel-body">
            {props.children}
        </ScrollArea>
    </section>
}
