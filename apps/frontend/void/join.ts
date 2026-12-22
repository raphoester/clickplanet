import {bindMap, describeCell} from "./controls"
import {mapAssets} from "./engine"
import {crossingGuide, crossingStatus} from "./filaments"
import {connection, Practice, type Update} from "./practice"
import {Front} from "./render"

const node = (id: string) => document.getElementById(id)!
const loading = node("start")
const phase = node("phase")
const canvas = node("world") as HTMLCanvasElement
const won = node("won") as HTMLDialogElement
const toast = node("toast")

async function join() {
    const key = location.hash.slice(1)
    if (!/^[A-Z2-7]{26,64}$/.test(key) || !/^https?:$/.test(location.protocol)) {
        loading.textContent = "Ouvre le lien de répétition envoyé par l’organisateur."
        return
    }
    const {api, sitekey} = JSON.parse(node("connection").textContent!) as {api: string; sitekey: string}
    const {area, flags} = await mapAssets()
    const map = new Front(canvas, area, flags)
    let clearTouch: ((time: number) => void) | undefined
    let latest: Update | undefined,
        syncAt = 0,
        painted = 0,
        dirty = true,
        hideToast = 0
    const aim = (id: number) => describeCell(map, id)
    const warn = (message: string, closed: boolean) => {
        if (closed || !latest) {
            loading.hidden = false
            loading.textContent = message
        } else {
            toast.textContent = message
            toast.hidden = false
            hideToast = Infinity
        }
    }
    function sync(update: Update) {
        const {state: s, scene} = update
        const old = latest
        latest = update
        loading.hidden = true
        if (hideToast === Infinity) toast.hidden = true
        if (s.phase !== "combat" && s.phase !== "eruption") {
            node("outcome").textContent = s.phase === "defeated" ? "Le Void a disparu" : "Fin de la répétition"
            node("result").textContent =
                s.phase === "defeated" ? "Les joueurs ont libéré la carte." : "La régie a mis fin à cet essai."
            phase.hidden = true
            if (!won.open) won.showModal()
            return
        }
        syncAt = performance.now()
        if (scene !== old?.scene) {
            map.set(scene, syncAt, !old)
            if (!old) {
                map.resize()
                clearTouch = bindMap(canvas, map, tap, aim, () => {
                    dirty = true
                })
                canvas.focus({preventScroll: true})
            }
            aim(map.aim)
        }
        node("status").textContent =
            scene.Hearts.length +
            (scene.Hearts.length > 1 ? " cœurs" : " cœur") +
            " · " +
            scene.Cells.length +
            (scene.Cells.length > 1 ? " cases" : " case")
        const n = Math.floor(s.balanceTenths / 10)
        node("saved").textContent = String(s.saved)
        node("amount").textContent = String(n)
        node("meter").style.transform = "scaleX(" + s.balanceTenths / 600 + ")"
        node("refill").textContent = n > 0 ? "+0,4 / s" : "Dans " + Math.ceil((10 - s.balanceTenths) / 4) + " s"
        document.querySelector(".balance")!.classList.toggle("dry", n === 0)
        const remaining = (beats: number) => Math.ceil((beats * 6 - (s.ticks % 6)) / 4) + " s"
        phase.textContent = s.paused
            ? "La régie a mis le jeu en pause"
            : s.eruptionLeft
              ? "Riposte dans " + remaining(s.eruptionLeft)
              : s.contained
                ? "Expansion bloquée"
                : s.response === "defend"
                  ? "Défense renforcée · " + remaining(s.responseLeft)
                  : s.response === "brake"
                    ? "Propagation freinée · " + remaining(s.responseLeft)
                    : s.counterattackBeats
                      ? "Contre-attaque · " + remaining(s.counterattackBeats)
                      : crossingStatus(scene) || "Répétition en direct"
        phase.dataset.kind = s.eruptionLeft || s.response === "defend" ? "wave" : scene.Filaments?.length ? "sea" : "safe"
        phase.hidden = false
        node("guide").textContent = s.paused
            ? "Tes clics de saison restent intacts."
            : s.eruptionLeft
              ? "Attends la fin de l’éruption pour attaquer."
              : crossingGuide(scene) || (map.camera.zoom < 20
                ? "Zoome sur le bord du Void pour viser les boucliers."
                : "Frappe 3 fois la même case du bord. Dégage les cœurs.")
        if (!old && scene.Filaments?.length) map.fit(undefined, true)
        dirty = true
    }
    const client = new Practice(connection(api, sitekey), key, area.Board, area.Epicentre, sync, warn)
    function tap(id: number) {
        if (!latest || client.ended) return
        const {state} = latest
        const cell = map.cells.get(id)
        if (!cell) return
        if (!cell.Open || state.balanceTenths < 10) {
            toast.hidden = false
            toast.textContent = state.paused
                ? "Partie suspendue"
                : state.eruptionLeft
                  ? "Protégé pendant l’éruption"
                  : !cell.Open
                    ? "Attaque d’abord le bord"
                    : "Tes clics se rechargent"
            hideToast = performance.now() + 1600
            return
        }
        void client.strike(cell)
    }
    async function poll() {
        if (!document.hidden) await client.poll()
        if (!client.ended) window.setTimeout(poll, latest?.state.paused ? 800 : 400)
    }
    document.addEventListener("visibilitychange", () => {
        if (!document.hidden) void client.poll()
    })
    window.addEventListener("hashchange", () => location.reload())
    won.oncancel = e => e.preventDefault()
    function paint(now: number) {
        if (client.ended) return
        clearTouch?.(now)
        if (now > hideToast) toast.hidden = true
        if (latest && (dirty || now - painted > 1000 / 30)) {
            const s = latest.state
            const t = s.ticks * 250 + (s.paused ? 0 : Math.min(700, now - syncAt))
            node("beat").style.transform = "scaleX(" + (t % 1500) / 1500 + ")"
            map.paint(now, (t % 1500) / 1500, !s.paused && !s.contained && s.response !== "brake")
            dirty = false
            painted = now
        }
        requestAnimationFrame(paint)
    }
    requestAnimationFrame(paint)
    await poll()
}
join().catch(() => {
    loading.textContent = "Impossible d’ouvrir cette répétition. Recharge la page."
})
