import {ReactNode, useId, useRef} from "react";
import {createPortal} from "react-dom";
import {CloseIcon} from "./icons.tsx";
import ScrollArea from "@clickplanet/ui/ScrollArea.tsx";
import {useModalDialog} from "./useDialog.ts";
import {usePanelSound} from "../sound/interfaceSounds.ts";
import {t} from "../../i18n/page.ts";
import "./Modal.css"

export type ModalProps = {
    title: ReactNode;
    children: ReactNode;
    footer?: ReactNode;
    stayOnBackdropClick?: boolean;
    className?: string;
    onClose?: () => void;
}

const stays = () => {}

export default function Modal(props: ModalProps) {
    const panel = useRef<HTMLDivElement>(null)
    const titleId = useId()

    const onClose = props.onClose ?? stays
    useModalDialog(panel, onClose)
    usePanelSound()

    return createPortal(
        // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions
        <div
            className="modal"
            onClick={(e) => {
                if (props.stayOnBackdropClick) return
                if (e.target === e.currentTarget) onClose()
            }}>
            <div
                ref={panel}
                className={props.className ? `modal-content panel ${props.className}` : "modal-content panel"}
                role="dialog"
                aria-modal="true"
                aria-labelledby={titleId}
                tabIndex={-1}>
                <div className="modal-header">
                    <h2 id={titleId}>{props.title}</h2>
                    {props.onClose && <button type="button"
                            className="icon-button"
                            aria-label={t("common.close")}
                            onClick={props.onClose}>
                        <CloseIcon/>
                    </button>}
                </div>
                <ScrollArea className="modal-body">
                    {props.children}
                </ScrollArea>
                {props.footer && <div className="modal-footer">{props.footer}</div>}
            </div>
        </div>,
        document.body,
    )
}
