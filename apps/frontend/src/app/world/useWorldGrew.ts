import {useCallback, useEffect, useState} from "react"
import type {BoardAsset} from "@clickplanet/globe/domain/board.ts"
import {marked} from "../../domain/guides.ts"
import {WORLD_BEFORE, type WorldGrew, worldGrewKept, worldGrewOn} from "../../domain/worldGrew.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {boardNamed} from "../viewer/boards.ts"

function seenBoard(board: string): string | null {
    return marked(useGuides.getState().marks, "worldGrew", board) ? board : null
}

// "The world grew", due once the board the page draws is known, the account's marks are, and whether this is a first
// visit is: see domain/worldGrew.ts.
export function useWorldGrew(board: Promise<BoardAsset>, firstVisit: boolean | undefined): {grew?: WorldGrew, dismiss: () => void} {
    const known = useGuides((guides) => guides.known)
    const mark = useGuides((guides) => guides.mark)
    const [grew, setGrew] = useState<WorldGrew>()

    useEffect(() => {
        if (!known || firstVisit === undefined) return
        let live = true
        board.then((drawn) => {
            const before = boardNamed(WORLD_BEFORE)
            if (!live || before === undefined) return
            const seen = seenBoard(drawn.name)
            if (worldGrewKept(drawn, seen, firstVisit)) mark("worldGrew", drawn.name)
            setGrew(worldGrewOn(drawn, before, seen, firstVisit))
        }, () => {})
        return () => {
            live = false
        }
    }, [board, firstVisit, known, mark])

    const dismiss = useCallback(() => {
        if (grew) mark("worldGrew", grew.board)
        setGrew(undefined)
    }, [grew, mark])

    return {grew, dismiss}
}
