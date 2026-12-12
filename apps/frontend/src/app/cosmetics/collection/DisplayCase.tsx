import {type ReactNode, useState} from "react"
import {t} from "../../../i18n/page.ts"
import type {CollectionProps} from "./collectionTypes.ts"

type Artwork = Pick<CollectionProps, "player" | "renderArt">

type DisplayCaseProps = Artwork & Pick<CollectionProps, "mapBackdrop"> & {
    itemId: string
    label: string
    celebrate: boolean
    children: ReactNode
}

export function DisplayCase({player, renderArt, mapBackdrop, itemId, label, celebrate, children}: DisplayCaseProps) {
    const [actual, setActual] = useState(false)
    const plate = itemId.startsWith("nameplate.")
    const tag = plate && actual
    return <div className="collection-case">
        <div className="collection-lining">
            <div className="collection-stage" data-celebrate={celebrate}>
                {tag && mapBackdrop && <div className="collection-map" aria-hidden="true">{mapBackdrop}</div>}
                <div className="collection-art" key={itemId} role="img"
                     aria-label={t("collection.preview", {name: player.displayName, item: label})}>
                    {renderArt({player, itemId, size: tag ? "tag" : "showcase"})}
                </div>
                {plate && <button type="button" className="collection-size" onClick={() => setActual(!actual)}>
                    {tag ? t("collection.closeUp") : t("collection.actualSize")}
                </button>}
            </div>
            {children}
        </div>
    </div>
}

type Choice = {
    id: string
    itemId: string
    name: string
    detail?: string
}

type TrayProps = Artwork & {
    label: string
    choices: readonly Choice[]
    selected: string
    onChoose: (id: string) => void
}

export function Tray({label, choices, selected, onChoose, player, renderArt}: TrayProps) {
    if (choices.length < 2) return null
    return <div className="collection-tray" role="group" aria-label={label}>
        {choices.map(({id, itemId, name, detail}) =>
            <button type="button" key={id} className="collection-choice" aria-pressed={id === selected}
                    onClick={() => onChoose(id)}>
                <span className="collection-sample" aria-hidden="true">
                    {renderArt({player, itemId, size: "thumbnail"})}
                </span>
                <span>{name}</span>
                {detail && <span className="collection-choice-detail">{detail}</span>}
            </button>)}
    </div>
}
