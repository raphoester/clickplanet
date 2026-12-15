import {ReactNode} from "react"
import {t} from "../../i18n/page.ts"
import {CrownIcon} from "@clickplanet/ui/icons.tsx"
import {useShopDisplay} from "../shop/useShopDisplay.ts"
import {useFlagForm} from "./flagFormStore.ts"
import type {MapShot} from "./mapShot.ts"
import "./FlagSubmission.css"

export type FlagCardProps = {
    name: string
    // The map at the capital with the flag on it and the capital crowned, once the globe took it.
    shot?: MapShot
    // The picture alone, until then.
    picture?: string
    // The capital's place, or its coordinates.
    capital?: string
    chip?: ReactNode
}

// The flag as the players will see it: the game's own map around its capital, its name and the capital's place.
export default function FlagCard({name, shot, picture, capital, chip}: FlagCardProps) {
    const making = useFlagForm(({step}) => step.kind === "make")
    const entry = useFlagForm((form) => form.entry)
    const preview = useShopDisplay<HTMLImageElement>("preview", {entry, product: "flag"}, making && !!shot)
    return <div className="panel-box halftone flag-card">
        {(shot || picture) && <span className={shot?.atSea ? "flag-card-map flag-card-map--sea" : "flag-card-map"} aria-hidden="true">
            {shot && <img ref={preview} className="flag-card-shot" src={shot.url} alt=""
                          style={shot.atSea ? undefined : {width: shot.width, height: shot.height}}/>}
            {(!shot || shot.atSea) && picture && <img className="flag-card-picture" src={picture} alt=""/>}
        </span>}
        <span className="flag-card-text">
            <span className={name ? "flag-card-name" : "flag-card-name flag-card-name--empty"}>
                {name || t("flagSubmission.namePlaceholder")}
            </span>
            {capital && <span className="flag-card-capital"><CrownIcon size={14}/>{capital}</span>}
            {chip}
        </span>
    </div>
}
