import {type ReactNode, useState} from "react"
import {t} from "../../../i18n/page.ts"
import {useShopPanel} from "../../shop/shopPanelStore.ts"
import {useShopDisplay} from "../../shop/useShopDisplay.ts"
import {journeyProduct} from "../offers.ts"
import type {CollectionProps} from "./collectionTypes.ts"

type Artwork = Pick<CollectionProps, "player" | "renderArt">

type DisplayCaseProps = Artwork & Pick<CollectionProps, "mapBackdrop"> & {
    itemId: string
    productId?: string
    label: string
    celebrate: boolean
    children: ReactNode
}

export function DisplayCase(props: DisplayCaseProps) {
    const [actual, setActual] = useState(false)
    return <div className="collection-case">
        <div className="collection-lining">
            <Stage key={props.productId ?? ""} {...props} actual={actual} toggle={() => setActual(!actual)}/>
            {props.children}
        </div>
    </div>
}

function Stage({player, renderArt, mapBackdrop, itemId, productId, label, celebrate, actual, toggle}:
    DisplayCaseProps & {actual: boolean, toggle: () => void}) {
    const entry = useShopPanel(panel => panel.entry) ?? "collection"
    const product = journeyProduct(productId)
    const impression = useShopDisplay<HTMLDivElement>("impression", {entry, product}, !!product)
    const plate = itemId.startsWith("nameplate.")
    const tag = plate && actual
    return <div ref={impression} className="collection-stage" data-celebrate={celebrate}>
        {tag && mapBackdrop && <div className="collection-map" aria-hidden="true">{mapBackdrop}</div>}
        <Preview key={itemId} productId={productId} label={t("collection.preview", {name: player.displayName, item: label})}>
            {renderArt({player, itemId, size: tag ? "tag" : "showcase"})}
        </Preview>
        {plate && <button type="button" className="collection-size" onClick={toggle}>
            {tag ? t("collection.closeUp") : t("collection.actualSize")}
        </button>}
    </div>
}

function Preview({productId, label, children}: {productId?: string, label: string, children: ReactNode}) {
    const entry = useShopPanel(panel => panel.entry) ?? "collection"
    const product = journeyProduct(productId)
    const preview = useShopDisplay<HTMLDivElement>("preview", {entry, product}, !!product)
    return <div ref={preview} className="collection-art" role="img" aria-label={label}>{children}</div>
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
