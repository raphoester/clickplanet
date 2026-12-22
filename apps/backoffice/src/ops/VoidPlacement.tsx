import {useCallback, useState} from "react"
import {loadPlaces} from "../boards/places.ts"
import {distanceKm, globeLinkOf, kmWords, pastedPlaceOf, type Place, placeWords} from "../flags/pin.ts"
import type {VoidCoordinates} from "../gen/grpc/planet/v1/admin_pb.ts"
import {CapitalMap} from "../submissions/CapitalMap.tsx"
import {useCall} from "../useCall.ts"
import {colonySize, located, readSite, type Site, siteNames} from "./voidSites.ts"

export function VoidPlacement({board, value, change, disabled}: {
    board: string, value: Site[], change: (next: Site[]) => void, disabled: boolean,
}) {
    const [editing, edit] = useState<number>()
    function update(key: number, site: Site) {
        change(value.map((current, i) => key === i ? site : current))
    }
    function field(site: Site, key: number) {
        const name = siteNames[key]
        return <fieldset key={name} className="void-site" disabled={disabled}>
            <legend>{name} · {key === 0 ? "0s" : "+6s"}</legend>
            <div className="void-pick">
                <select aria-label={name + " placement"} value={site.mode} onChange={e => {
                    if (key === editing) edit(undefined)
                    update(key, e.target.value === "gps" ? {mode: "gps", latitude: "", longitude: ""}
                        : e.target.value === "tile" ? {mode: "tile", tile: ""} : {mode: "auto"})
                }}>
                    <option value="auto">Automatic</option>
                    <option value="gps">Coordinates</option>
                    <option value="tile">Tile ID</option>
                </select>
                <button type="button" className="button-small" aria-expanded={editing === key}
                    aria-label={(editing === key ? "Close map for " : "Pick on map for ") + name}
                    onClick={() => edit(editing === key ? undefined : key)}>
                    {editing === key ? "Close map" : "Pick on map"}
                </button>
            </div>
            {site.mode === "tile" && <label className="field">{name} tile
                <input type="text" inputMode="numeric" value={site.tile} onChange={e => update(key, {mode: "tile", tile: e.target.value.trim()})}/>
            </label>}
            {site.mode === "gps" && <div className="void-degrees">
                {(["latitude", "longitude"] as const).map(axis => <label key={axis} className="field">
                    {axis === "latitude" ? "Latitude" : "Longitude"}
                    <input type="text" value={site[axis]} aria-label={name + " " + axis}
                        placeholder={axis === "latitude" ? "−90 … 90" : "−180 … 180"}
                        onPaste={e => {
                            const text = e.clipboardData.getData("text")
                            // A lone decimal comma, e.g. 48,137, belongs to one field.
                            const pair = /[.;\s]/.test(text.trim()) ? pastedPlaceOf(text) : undefined
                            if (!pair) return
                            e.preventDefault()
                            update(key, located(pair))
                        }}
                        onChange={e => update(key, {...site, [axis]: e.target.value})}/>
                </label>)}
            </div>}
            {!readSite(site) && <small className="action-refused">
                {site.mode === "tile" ? "Enter a positive whole tile number." : "Enter both coordinates in decimal degrees."}
            </small>}
        </fieldset>
    }
    return <>
        <div className="void-row">
            <label className="field">Starting fronts
                <select value={value.length} disabled={disabled} onChange={e => {
                    edit(undefined)
                    change(Array.from({length: Number(e.target.value)}, (_, i) => value[i] ?? {mode: "auto"}))
                }}>
                    {siteNames.map((_, i) => <option value={i+1} key={i}>
                        {i+1} {i ? "fronts" : "front"} · {(i+1)*colonySize} tiles
                    </option>)}
                </select>
            </label>
            <span className="hint">Attacks open at 15s. The Void then defends for 30s.</span>
        </div>
        <div className="void-sites">{value.map(field)}</div>
        {editing !== undefined && <SiteMap key={editing} board={board} name={siteNames[editing]} place={readSite(value[editing])?.coordinates}
            other={value.flatMap((site, i) => {
                const place = readSite(site)?.coordinates
                return place && i !== editing ? [{name: siteNames[i], place}] : []
            })}
            move={disabled ? undefined : p => update(editing, located(p))}/>}
        <p className="hint">Automatic placement favours open ground. Coordinates search up to 75 km away.
            {value.length > 1 && " The second front needs a separate large landmass about 4,100–15,900 km from the origin."}
            {value.length > 2 && " Other fronts can share a continent. Each needs its own 400 tiles."}</p>
    </>
}

// Only load the board when the operator opens the picker. The server
// checks the real territory and protections when Preview is pressed.
function SiteMap({board, name, place, other, move}: {
    board: string, name: string, place?: Place, other: {name: string, place: Place}[], move?: (p: Place) => void,
}) {
    const [map, retry] = useCall(useCallback(() => loadPlaces(board), [board]))
    if (map.state === "loading") return <span role="status">Loading {board}…</span>
    if (map.state === "failed") return <div role="alert">Map unavailable. You can still enter coordinates. <button type="button" className="button-small" onClick={retry}>Retry</button></div>
    return <div>
        <p className="hint">Tap to set <strong>{name}</strong>. Drag to pan and pinch or scroll to zoom.</p>
        {place && <p className="hint">{name} · <a href={globeLinkOf(place)} target="_blank" rel="noreferrer">{placeWords(place)} ↗</a></p>}
        <CapitalMap places={map.value} capital={place} focusLabel="Site" name={name} icon={null}
            marks={other.map(mark => ({...mark, key: mark.name, kind: "flag", icon: null}))}
            onMove={move} label={"Choose " + name + " on " + board}/>
    </div>
}

export function ResolvedSite({pin, requested}: {pin?: VoidCoordinates, requested?: Place}) {
    if (pin?.latitude === undefined || pin.longitude === undefined) return null
    const site = {latitude: pin.latitude, longitude: pin.longitude}
    return <small className="void-location">
        <a href={globeLinkOf(site)} target="_blank" rel="noreferrer">{placeWords(site)} ↗</a>
        {requested && <span>{kmWords(distanceKm(site, requested))} from pin</span>}
    </small>
}
