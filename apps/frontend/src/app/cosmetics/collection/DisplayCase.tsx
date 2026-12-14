import {type CSSProperties, Fragment, type ReactNode, useLayoutEffect, useRef, useState} from "react"
import {PlayIcon} from "@clickplanet/ui/icons.tsx"
import {t} from "../../../i18n/page.ts"
import {type Emote, emotePacks} from "../../chat/emotes.ts"
import {useShopPanel} from "../../shop/shopPanelStore.ts"
import {useShopDisplay} from "../../shop/useShopDisplay.ts"
import {EmoteArt} from "../art/index.ts"
import {journeyProduct} from "../offers.ts"
import type {StageArt} from "../renderArt.tsx"
import {categoryOf} from "./catalog.ts"
import type {CollectionProps} from "./collectionTypes.ts"

type Artwork = Pick<CollectionProps, "player"> & {renderArt: (art: StageArt) => ReactNode}

type DisplayCaseProps = Artwork & Pick<CollectionProps, "mapBackdrop"> & {
    itemId: string
    productId?: string
    label: string
    celebrate: boolean
    children: ReactNode
}

type View = "showcase" | "tag"

export function DisplayCase(props: DisplayCaseProps) {
    const [view, setView] = useState<View>("showcase")
    return <div className="collection-case prism">
        <div className="collection-lining prism-in">
            <Stage key={props.productId ?? ""} {...props} view={view} onView={setView}/>
            {props.children}
        </div>
    </div>
}

function Stage({player, renderArt, mapBackdrop, itemId, productId, label, celebrate, view, onView}:
    DisplayCaseProps & {view: View, onView: (view: View) => void}) {
    const entry = useShopPanel(panel => panel.entry) ?? "collection"
    const product = journeyProduct(productId)
    const impression = useShopDisplay<HTMLDivElement>("impression", {entry, product}, !!product)
    const frame = categoryOf(itemId) === "frame"
    const effect = itemId.startsWith("effect.")
    const [play, replay] = useState(0)
    const [reaction, choose] = useState<Emote["reaction"]>(0)
    const pack = emotePacks.find(value => value.id === itemId)
    const art: StageArt = {player, itemId, size: frame ? view : "showcase", reaction: pack && reaction}
    return <div ref={impression} className="collection-stage" data-celebrate={celebrate}>
        {art.size === "tag" && mapBackdrop && <div className="collection-map" aria-hidden="true">{mapBackdrop}</div>}
        <Preview key={itemId} productId={productId}
                 label={effect ? label : t("collection.preview", {name: player.displayName, item: label})}>
            {/* Restart only the artwork. Preview owns the visible-item report. */}
            <Fragment key={play}>{renderArt(art)}</Fragment>
        </Preview>
        {effect && <button type="button" className="button button-secondary button-mini collection-replay"
                           onClick={() => replay(n => n + 1)}>
            <PlayIcon size={16}/>{t("collection.replayEffect")}
        </button>}
        {pack && <div className="collection-reactions" role="group" aria-label={t("chat.emote.preview")}>
            {pack.emotes.map(emote => <button key={emote.reaction} type="button" aria-pressed={reaction === emote.reaction}
                                             aria-label={t(emote.label)} onClick={() => choose(emote.reaction)}>
                <EmoteArt design={emote.design} reaction={emote.reaction}/>
            </button>)}
        </div>}
        {frame && <div className="collection-size segments segments-quiet" role="group" aria-label={t("collection.frameUse")}>
            <button type="button" className="segment" aria-pressed={view === "showcase"} onClick={() => onView("showcase")}>
                {t("collection.profilePreview")}
            </button>
            <button type="button" className="segment" aria-pressed={view === "tag"} onClick={() => onView("tag")}>
                {t("collection.mapPreview")}
            </button>
        </div>}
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
    detail?: ReactNode
}

type TrayProps = Artwork & {
    label: string
    choices: readonly Choice[]
    selected: string
    onChoose: (id: string) => void
}

export function Tray({label, choices, selected, onChoose, player, renderArt}: TrayProps) {
    if (choices.length < 2) return null
    // One size for every name of the tray: the one at which its longest word fits a card.
    const longest = Math.max(...choices.flatMap(({name}) => name.split(/\s+/).map(word => [...word].length)))
    return <div className="collection-tray" role="group" aria-label={label}
                style={{"--name-chars": longest} as CSSProperties}>
        {choices.map(({id, itemId, name, detail}) =>
            <button type="button" key={id} className={id === selected ? "collection-choice panel-box panel-box-picked halftone" : "collection-choice panel-box halftone"}
                    aria-pressed={id === selected}
                    onClick={() => onChoose(id)}>
                <span className="collection-sample" aria-hidden="true">
                    {renderArt({player, itemId, size: "thumbnail"})}
                </span>
                <span className="panel-box-name collection-choice-name"><span>{name}</span></span>{" "}
                {detail && <span className="collection-choice-detail">{detail}</span>}
            </button>)}
    </div>
}
