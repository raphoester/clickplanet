import type {MapView, Rendering} from "@clickplanet/globe/domain/display.ts"

const MAP_VIEWS: readonly MapView[] = ["big", "split", "tiles"]

// "flags" was the old switch's on, from before "big" and "split": it reads as the default.
function isMapView(value: unknown): value is MapView {
    return MAP_VIEWS.some((view) => view === value)
}

export type DisplaySettings = {
    mapView: MapView
    rendering: Rendering
    // The puff on a tile taken and the streak by the pointer: a switch, so it can be turned off and measured.
    clickEffects: boolean
    // The name over the tile another player clicked last.
    playerTags: boolean
}

export const DISPLAY_SETTINGS_STORAGE_KEY = "clickplanet-display-settings"

export const DEFAULT_DISPLAY_SETTINGS: DisplaySettings = {mapView: "split", rendering: "sharp", clickEffects: true, playerTags: true}

export function parseDisplaySettings(raw: string | null): DisplaySettings {
    if (raw === null) return DEFAULT_DISPLAY_SETTINGS

    let stored: unknown
    try {
        stored = JSON.parse(raw)
    } catch {
        return DEFAULT_DISPLAY_SETTINGS
    }
    if (typeof stored !== "object" || stored === null) return DEFAULT_DISPLAY_SETTINGS

    // "divisions" was the Map setting's, Countries or Provinces, until the zoom chose them (2026-11-19): it is dropped.
    const {mapView, rendering, clickEffects, playerTags} = stored as {
        mapView?: unknown, rendering?: unknown, clickEffects?: unknown, playerTags?: unknown,
    }
    return {
        mapView: isMapView(mapView) ? mapView : DEFAULT_DISPLAY_SETTINGS.mapView,
        rendering: rendering === "sharp" || rendering === "soft" ? rendering : DEFAULT_DISPLAY_SETTINGS.rendering,
        clickEffects: typeof clickEffects === "boolean" ? clickEffects : DEFAULT_DISPLAY_SETTINGS.clickEffects,
        playerTags: typeof playerTags === "boolean" ? playerTags : DEFAULT_DISPLAY_SETTINGS.playerTags,
    }
}
