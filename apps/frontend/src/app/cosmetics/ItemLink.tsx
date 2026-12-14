import type {ReactNode} from "react"
import {t} from "../../i18n/page.ts"
import {nameOf} from "./collection/catalog.ts"
import {discover, useDiscoverable} from "./discover.ts"
import "./ItemLink.css"

type Props = {
    itemId: string
    entry: "tag" | "profile" | "country" | "season"
    onClose: () => void
    own?: boolean
    children?: ReactNode
}

// An offer can disappear between rendering and pressing. Keep the current panel if the handoff failed.
export default function ItemLink({itemId, entry, onClose, own, children}: Props) {
    if (!useDiscoverable(itemId)) return null

    return <button type="button" className="button button-mini button-secondary item-link" aria-haspopup="dialog"
                   onClick={() => {
                       if (discover(itemId, entry)) onClose()
                   }}>
        {children}
        {t(own ? "player.viewItem" : "player.tryOn", {item: nameOf(itemId)})}
    </button>
}
