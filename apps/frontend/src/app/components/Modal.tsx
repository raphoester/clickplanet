import SharedModal, {type ModalProps as SharedModalProps} from "@clickplanet/ui/Modal.tsx";
import {usePanelSound} from "../sound/interfaceSounds.ts";
import {t} from "../../i18n/page.ts";

export type ModalProps = Omit<SharedModalProps, "closeLabel">

// The shared modal, with ClickPlanet's panel sound and its close button named in the page's language.
export default function Modal(props: ModalProps) {
    usePanelSound()

    return <SharedModal {...props} closeLabel={t("common.close")}/>
}
