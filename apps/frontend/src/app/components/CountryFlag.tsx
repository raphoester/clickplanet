import {useEffect} from "react";
import SharedCountryFlag from "@clickplanet/ui/CountryFlag.tsx";
import {regions} from "@clickplanet/globe/atlas.ts";
import {knowsFlag, useFlags} from "../flags/flagsStore.ts";
import {VOID_FLAG} from "../../domain/countries.ts";
import voidMark from "./void-flag.svg";

export type CountryFlagProps = {
    code: string,
}

// The shared flag, with ClickPlanet's sold flags: a built flag is its sprite in the atlas, a sold one its own picture;
// a flag with neither, one the page does not know yet, is a plain grey flag.
export default function CountryFlag(props: CountryFlagProps) {
    const built = regions.has(props.code) || props.code === VOID_FLAG
    const picture = useFlags((store) => built ? undefined : store.catalog.pictureOf(props.code))
    const pictured = built || picture !== undefined
    useEffect(() => {
        if (!pictured && props.code !== "") knowsFlag(props.code)
    }, [props.code, pictured])

    if (props.code === VOID_FLAG) {
        return <span aria-hidden="true" className="country-flag country-flag--void" style={{width: "1.1em", height: ".8em"}}>
            <img src={voidMark} alt="" style={{display: "block", width: "100%", transform: "translateY(-7%)"}}/>
        </span>
    }
    return <SharedCountryFlag code={props.code} picture={picture}/>
}
