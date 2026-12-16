import type {ReactNode, Ref} from "react"
import CountryFlag from "@clickplanet/ui/CountryFlag.tsx"
import {t} from "../../../i18n/page.ts"
import MatchHeader from "../MatchHeader.tsx"
import {percentOf} from "./percents.ts"
import type {Hud} from "./view.ts"

type Props = {
    hud: Hud | null
    map: Ref<HTMLCanvasElement>
    colours: string[]
    flag?: string
    watching?: boolean
    onClose?: () => void
    tools?: ReactNode
    children?: ReactNode
}

export default function LoopHud({hud, map, colours, flag, watching, onClose, tools, children}: Props) {
    const shares = hud?.shares ?? []
    const mine = shares[0] ?? 0
    const leader = shares.length > 0 && mine >= Math.max(...shares)
    const status = watching
        ? <span className="chip">{t("battleTest.watchingLabel")}</span>
        : <div className={leader ? "loop-mine loop-mine--lead" : "loop-mine"}>
            <CountryFlag code={flag ?? ""}/>
            <span>{percentOf(mine)}</span>
        </div>

    return <>
        <div className="match-stick" hidden aria-hidden="true"/>
        <div className="match-top">
            {hud && <div className="loop-hud">
                <MatchHeader clock={hud.clock} status={status} tools={tools} onClose={onClose}/>
                <div className="loop-share-bar">
                    {shares.map((share, i) => <span key={i} style={{width: `${share * 100}%`, background: colours[i]}}/>)}
                </div>
            </div>}
            <div className="loop-instruments">
                <canvas hidden={!hud} className="loop-minimap" ref={map}/>
                {hud && children && <div className="loop-side">{children}</div>}
            </div>
        </div>
        {hud?.hint && !watching && <div className="loop-hint">{t("loopTest.hint")}</div>}
    </>
}
