import {type RefObject, useEffect, useState} from "react"
import type {PlaySound} from "@clickplanet/globe/soundPlayer.ts"
import type {BoardAsset} from "../domain/board.ts"
import {createGlobe, type Globe, type GlobeSound} from "./viewer/globe.ts"

// ClickPlanet's: the globe loads, is there, or did not load.
export type GlobeStatus = "loading" | "ready" | "failed"

// The globe drawn in the container, once its board's files have loaded, and how its load went.
export function useGlobe(container: RefObject<HTMLElement>, board: BoardAsset, playSound: PlaySound<GlobeSound>): {globe: Globe | undefined, status: GlobeStatus} {
    const [globe, setGlobe] = useState<Globe>()
    const [status, setStatus] = useState<GlobeStatus>("loading")

    useEffect(() => {
        const element = container.current
        if (element === null) return
        const abort = new AbortController()
        let made: Globe | undefined
        setStatus("loading")
        createGlobe(element, board, playSound, abort.signal)
            .then((each) => {
                if (abort.signal.aborted) {
                    each.dispose()
                    return
                }
                made = each
                setGlobe(each)
                setStatus("ready")
            })
            .catch((e: unknown) => {
                if (abort.signal.aborted) return
                console.error("the globe did not load", e)
                setStatus("failed")
            })
        return () => {
            abort.abort()
            made?.dispose()
            setGlobe(undefined)
        }
    }, [container, board, playSound])

    return {globe, status}
}
