import {useState} from "react"
import {PlayIcon} from "@clickplanet/ui/icons.tsx"
import {t} from "../../../i18n/page.ts"
import {nameOf} from "../collection/catalog.ts"
import ItemLink from "../ItemLink.tsx"
import {CaptureEffectPreview} from "./CaptureEffectPreview.tsx"
import "./HolderEffect.css"

type Props = {
    design: string
    discoverable: boolean
    mine: boolean
    onClose: () => void
}

export function HolderEffect({design, discoverable, mine, onClose}: Props) {
    const [replay, setReplay] = useState(0)
    const name = nameOf(design)
    return <div className="holder-effect" role="group" aria-label={name}>
        <span className="holder-effect-sample">
            <CaptureEffectPreview key={replay} design={design} size="tag" play={replay > 0}/>
            <button type="button" className="holder-effect-replay" title={t("collection.replayEffect")}
                    aria-label={t("collection.replayEffect")} onClick={() => setReplay(n => n + 1)}>
                <PlayIcon size={14}/>
            </button>
        </span>
        {discoverable ? <ItemLink itemId={design} entry="tag" own={mine} onClose={onClose}/> : name}
    </div>
}
