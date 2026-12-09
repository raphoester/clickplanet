// ClickPlanet's words for a globe that did not load, in place of a page to play on an empty sky.
export function GlobeFailed() {
    return (
        <div className="overlay" role="alert">
            <p className="note">The globe could not be loaded</p>
            <button type="button" className="button button-action" onClick={() => window.location.reload()}>Reload</button>
        </div>
    )
}
