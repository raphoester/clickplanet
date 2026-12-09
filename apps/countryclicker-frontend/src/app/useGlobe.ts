import {type RefObject, useEffect, useState} from "react"
import type {PlaySound} from "@clickplanet/globe/soundPlayer.ts"
import type {BoardAsset} from "../domain/board.ts"
import {createGlobe, type Globe, type GlobeSound} from "./viewer/globe.ts"

// The globe drawn in the container, once its board's files have loaded.
export function useGlobe(container: RefObject<HTMLElement>, board: BoardAsset, playSound: PlaySound<GlobeSound>): Globe | undefined {
    const [globe, setGlobe] = useState<Globe>()

    useEffect(() => {
        const element = container.current
        if (element === null) return
        const abort = new AbortController()
        let made: Globe | undefined
        createGlobe(element, board, playSound, abort.signal)
            .then((each) => {
                made = each
                setGlobe(each)
            })
            .catch((e: unknown) => {
                if (!abort.signal.aborted) console.error("the globe did not load", e)
            })
        return () => {
            abort.abort()
            made?.dispose()
            setGlobe(undefined)
        }
    }, [container, board, playSound])

    return globe
}
