import {useCallback} from "react"
import {captureEffect, CREST_EVERY, hasCaptureEffect} from "./captureEffect.ts"

type Props = {
    design: string
    size: "showcase" | "thumbnail" | "tag"
    play?: boolean
}

// The same two poses as on the globe. Only a change of selection or an explicit replay restarts them.
export function CaptureEffectPreview({design, size, play = true}: Props) {
    const draw = useCallback((node: HTMLSpanElement | null) => {
        if (!node) return
        const crest = captureEffect(design, CREST_EVERY)
        if (!crest) return
        const take = play && size !== "thumbnail" && captureEffect(design, 1)
        if (take) node.replaceChildren(take, crest)
        else node.replaceChildren(crest)
    }, [design, size, play])
    if (!hasCaptureEffect(design)) return null
    return <span ref={draw} className={`capture-preview capture-preview--${size}`} aria-hidden="true"/>
}
