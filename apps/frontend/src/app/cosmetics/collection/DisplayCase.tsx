import {type ReactNode, useLayoutEffect, useRef, useState} from "react"
import {t} from "../../../i18n/page.ts"
import {type Emote, emotePacks} from "../../chat/emotes.ts"
import {useShopPanel} from "../../shop/shopPanelStore.ts"
import {useShopDisplay} from "../../shop/useShopDisplay.ts"
import {EmoteArt} from "../art/index.ts"
import {journeyProduct} from "../offers.ts"
import type {StageArt} from "../renderArt.tsx"
import type {CollectionProps} from "./collectionTypes.ts"

type Artwork = Pick<CollectionProps, "player"> & {renderArt: (art: StageArt) => ReactNode}

type DisplayCaseProps = Artwork & Pick<CollectionProps, "mapBackdrop"> & {
    itemId: string
    itemIds?: readonly string[]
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

function Stage({player, renderArt, mapBackdrop, itemId, itemIds, productId, label, celebrate, actual, toggle}:
    DisplayCaseProps & {actual: boolean, toggle: () => void}) {
    const entry = useShopPanel(panel => panel.entry) ?? "collection"
    const product = journeyProduct(productId)
    const impression = useShopDisplay<HTMLDivElement>("impression", {entry, product}, !!product)
    const plate = itemId.startsWith("nameplate.")
    const tag = plate && actual
    // The displayed offer may be a historical order. Never pair an unrelated inventory item with a frame.
    const companionPlate = itemId.startsWith("frame.") ? itemIds?.find(id => id.startsWith("nameplate.")) : undefined
    const [reaction, choose] = useState<Emote["reaction"]>(0)
    const pack = emotePacks.find(value => value.id === itemId)
    const art: StageArt = {player, itemId, size: tag ? "tag" : "showcase", companionPlate, reaction: pack && reaction}
    return <div ref={impression} className="collection-stage" data-celebrate={celebrate}>
        {tag && mapBackdrop && <div className="collection-map" aria-hidden="true">{mapBackdrop}</div>}
        <Preview key={itemId} productId={productId} label={t("collection.preview", {name: player.displayName, item: label})}>
            {renderArt(art)}
        </Preview>
        {pack && <div className="collection-reactions" role="group" aria-label={t("chat.emote.preview")}>
            {pack.emotes.map(emote => <button key={emote.reaction} type="button" aria-pressed={reaction === emote.reaction}
                                             aria-label={t(emote.label)} onClick={() => choose(emote.reaction)}>
                <EmoteArt design={emote.design} reaction={emote.reaction}/>
            </button>)}
        </div>}
        {plate && <button type="button" className="collection-size" onClick={toggle}>
            {tag ? t("collection.closeUp") : t("collection.actualSize")}
        </button>}
    </div>
}

function Preview({productId, label, children}: {productId?: string, label: string, children: ReactNode}) {
    const entry = useShopPanel(panel => panel.entry) ?? "collection"
    const product = journeyProduct(productId)
    const preview = useShopDisplay<HTMLDivElement>("preview", {entry, product}, !!product)
    const slot = useRef<HTMLDivElement>(null)

    // A wrapped name or a late title can make the illustration taller than its row. Scale only the
    // painted result, so neither the measured size nor the space for the controls depends on the scale.
    useLayoutEffect(() => {
        const area = slot.current
        const art = preview.current
        if (!area || !art || typeof ResizeObserver === "undefined") return
        const observer = new ResizeObserver(() => {
            const height = art.offsetHeight
            art.style.scale = height > area.clientHeight ? String(area.clientHeight / height) : ""
        })
        observer.observe(area)
        observer.observe(art)
        return () => observer.disconnect()
    }, [preview])

    return <div ref={slot} className="collection-view">
        <div ref={preview} className="collection-art" role="img" aria-label={label}>{children}</div>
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
