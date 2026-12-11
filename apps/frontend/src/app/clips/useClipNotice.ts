import {useCallback, useEffect, useMemo, useRef, useState} from "react"
import {Appearance, ClipsBackend} from "../../backends/clips.ts"
import {appearanceToShow, readDue, shownWith} from "../../domain/clipAppearances.ts"
import {keysOf} from "../../domain/guides.ts"
import {useGuides} from "../guides/guidesStore.ts"
import {usePageVisible} from "@clickplanet/ui/usePageVisible.ts"

const NONE: readonly Appearance[] = []

export type ClipNotice = {
    appearance?: Appearance
    dismiss: (appearance: Appearance) => void
}

// Once per account: none before the account's marks are known.
export function useClipNotice(backend: ClipsBackend, account: string | undefined): ClipNotice {
    const [read, setRead] = useState<{account: string, appearances: readonly Appearance[]}>()
    const known = useGuides((guides) => guides.known)
    const marks = useGuides((guides) => guides.marks)
    const mark = useGuides((guides) => guides.mark)
    const shown = useMemo(() => keysOf(marks, "clip"), [marks])
    const lastRead = useRef<{account: string, at: number}>()
    const visible = usePageVisible()

    useEffect(() => {
        if (account === undefined) {
            lastRead.current = undefined
            return
        }
        if (!visible) return
        const now = Date.now()
        if (lastRead.current?.account === account && !readDue(lastRead.current.at, now)) return

        lastRead.current = {account, at: now}
        backend.appearances().then(
            (appearances) => {
                if (lastRead.current?.account === account) setRead({account, appearances})
            },
            (e) => console.error("Could not read the clips you are in", e),
        )
    }, [backend, account, visible])

    const appearances = read && read.account === account ? read.appearances : NONE

    const dismiss = useCallback((appearance: Appearance) => {
        for (const id of shownWith([appearance, ...appearances])) mark("clip", id)
    }, [appearances, mark])

    return {appearance: known ? appearanceToShow(appearances, shown) : undefined, dismiss}
}
