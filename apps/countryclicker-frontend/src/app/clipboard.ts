// ClickPlanet's writeToClipboard (apps/frontend/src/app/share/deliverShare.ts): the clipboard API, else a selection.
export async function writeToClipboard(text: string): Promise<boolean> {
    try {
        await navigator.clipboard.writeText(text)
        return true
    } catch {
        // An in-app browser often refuses the clipboard API and still copies a selection.
        return copySelected(text)
    }
}

function copySelected(text: string): boolean {
    const box = document.createElement("textarea")
    box.value = text
    box.readOnly = true
    box.style.position = "fixed"
    box.style.opacity = "0"
    document.body.appendChild(box)
    box.select()
    try {
        return document.execCommand("copy")
    } catch {
        return false
    } finally {
        box.remove()
    }
}
