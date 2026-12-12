import {useEffect, useRef} from "react"
import type {CoinsBackend} from "../coins/coinsStore.ts"
import {useFlagForm} from "../flags/flagFormStore.ts"
import {useFlagSubmissions} from "../flags/submissionsStore.ts"
import ShopPanel, {type ShopCollection} from "./ShopPanel.tsx"
import {forgetFlagIntent, resumeFlagIntent, useShopPanel} from "./shopPanelStore.ts"

type ShopPlaceProps = {
    backend: CoinsBackend
    afterSignIn?: boolean
    collection?: ShopCollection
}

// The dock can disappear before a click budget arrives or during a season break. The shop must still open.
export default function ShopPlace({backend, afterSignIn, collection}: ShopPlaceProps) {
    const shown = useShopPanel((panel) => panel.shown)
    const close = useShopPanel((panel) => panel.close)
    const who = useFlagSubmissions((store) => store.who)
    const visited = useRef(false)

    useEffect(() => {
        if (visited.current || (afterSignIn && who === "nobody")) return
        visited.current = true
        resumeFlagIntent(!!afterSignIn)
    }, [afterSignIn, who])

    useEffect(() => useFlagForm.subscribe(({shown, step}) => {
        if (!shown || step.kind !== "door") forgetFlagIntent()
        if (shown) close()
    }), [close])

    return shown ? <ShopPanel backend={backend} onClose={close} collection={collection}/> : null
}
