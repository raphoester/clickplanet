import type {Frame, Regulation} from "./engine"
import {crossingStatus} from "./filaments"

const node = (id: string) => document.getElementById(id)!
const button = (id: string) => node(id) as HTMLButtonElement
const pace = node("pace") as HTMLSelectElement
const panel = node("panel")
const phase = node("phase")
const beatsLeft = (s: Frame, beats: number) => Math.ceil(Math.max(0, beats * 6 - (s.Ticks % 6)) / 4) + " s"
const seconds = (ticks: number) => Math.floor(ticks / 4)
const stamp = (ticks: number) => Math.floor(seconds(ticks) / 60) + ":" + String(seconds(ticks) % 60).padStart(2, "0")

type Hooks = {
    layout: () => void
    tune: (strength: number, automatic: boolean, contain: boolean) => void
    speed: (speed: number) => void
    stop: () => void
}

// The desk is a local view of the same frames the simulator produces. Only
// the Go engine may spend energy, accept attacks or decide a correction.
export class Desk {
    private frame!: Frame
    private channel = false
    private samples: {ticks: number; count: number}[] = []

    constructor(private readonly hooks: Hooks) {
        const adjust = (action: (r: Regulation) => Partial<Regulation>) => () => {
            const r = this.frame.Regulation
            const next = {...r, ...action(r)}
            hooks.tune(next.Strength, next.Automatic, next.Contain)
        }
        button("weaken").onclick = adjust(r => ({Strength: Math.max(10, r.Strength - 25)}))
        button("strengthen").onclick = adjust(r => ({Strength: Math.min(300, r.Strength + 25)}))
        button("maximum").onclick = adjust(() => ({Strength: 300}))
        button("normal").onclick = adjust(() => ({Strength: 100}))
        button("automatic").onclick = adjust(r => ({Automatic: !r.Automatic}))
        button("contain").onclick = adjust(r => ({Contain: !r.Contain}))
        button("desk").onclick = () => this.open(panel.hidden)
        button("hide-panel").onclick = () => this.open(false)
        button("stop").onclick = () => {
            node("really-stop").hidden = false
        }
        button("cancel-stop").onclick = () => {
            node("really-stop").hidden = true
        }
        button("release").onclick = hooks.stop
        pace.innerHTML = node("speed").innerHTML
        pace.onchange = () => hooks.speed(Number(pace.value))
    }

    open(on: boolean) {
        const changed = panel.hidden === on
        panel.hidden = !on
        document.body.classList.toggle("directing", on)
        button("desk").setAttribute("aria-expanded", String(on))
        node("really-stop").hidden = true
        if (on) this.update()
        if (changed) this.hooks.layout()
    }

    sync(frame: Frame, reset: boolean, speed: number, ready: boolean) {
        this.frame = frame
        const r = frame.Regulation
        const active = r.Origin > 0 && frame.Cells.length > 0
        button("desk").hidden = !active
        if (reset) {
            this.samples = []
            this.channel = !!frame.Filaments?.length
            node("really-stop").hidden = true
        }
        if (!active) {
            this.open(false)
            phase.hidden = true
            return
        }
        if (frame.Ticks % 6 === 0 && this.samples.at(-1)?.ticks !== frame.Ticks) {
            this.samples.push({ticks: frame.Ticks, count: frame.Cells.length})
            if (this.samples.length > 81) this.samples.shift()
        }
        let text = ""
        if (ready) text = frame.Filaments?.length ? "La Manche · " + frame.Filaments.length + " filaments" : "Foyer détecté"
        else if (r.Remaining) text = "Éruption · riposte dans " + beatsLeft(frame, r.Remaining)
        else if (r.Contain) text = "Expansion bloquée"
        else if (r.Response === "defend") text = "Contraction · " + beatsLeft(frame, r.Hold)
        else if (r.Response === "brake") text = "Propagation freinée · " + beatsLeft(frame, r.Hold)
        else if (r.Counter) text = "Contre-attaque · " + beatsLeft(frame, r.Counter)
        else if (frame.Filaments?.length) text = crossingStatus(frame)
        else if (frame.Ticks < 76) text = "Le Void est vulnérable"
        phase.textContent = text
        phase.hidden = !text
        phase.dataset.kind = r.Remaining ? "wave" : r.Contain ? "safe" : r.Response || (frame.Filaments?.length ? "sea" : "safe")
        pace.value = String(speed)
        if (!panel.hidden) this.update()
    }

    private update() {
        const s = this.frame,
            r = s.Regulation
        node("event-time").textContent = r.Remaining ? stamp(s.Ticks) : "Combat · " + stamp(Math.max(0, s.Ticks - (this.channel ? 0 : 60)))
        node("land").textContent = s.Cells.length + (s.Cells.length === 1 ? " case" : " cases")
        node("allowance").hidden = !!r.Remaining
        node("allowance").textContent = "Marge +" + r.GrowthLeft
        node("trend").textContent = r.Remaining
            ? "Éruption"
            : (r.Change > 0 ? "+" : "") + r.Change + " en " + (this.channel ? 30 : Math.min(30, Math.max(0, seconds(s.Ticks) - 15))) + " s"
        node("growth").textContent = s.Power.toFixed(1).replace(".", ",") + " clics/s"
        node("effective").textContent = r.Remaining ? "Après la vague" : "Actuelle " + r.Effective + " %"
        node("effect").textContent = r.Paused
            ? "Horloge et frappes suspendues."
            : r.Remaining
              ? "Vague irrépressible. Pause ou arrêt possibles."
              : r.Contain
                ? "Les joueurs peuvent encore attaquer."
                : r.Response === "defend"
                  ? "Contraction · " + beatsLeft(s, r.Hold)
                  : r.Response === "brake"
                    ? "Frein · " + beatsLeft(s, r.Hold) + " sans conquête"
                    : !r.Automatic
                      ? "Manuel · vitesse limitée sur 30 s"
                      : r.Cooldown
                        ? "Nouvelle correction dans " + beatsLeft(s, r.Cooldown)
                        : "Auto · " +
                          r.Defences +
                          (r.Defences > 1 ? " défenses" : " défense") +
                          " · " +
                          r.Brakes +
                          (r.Brakes > 1 ? " freins" : " frein")
        button("weaken").disabled = r.Strength <= 10
        button("strengthen").disabled = r.Strength >= 300
        button("maximum").disabled = r.Strength >= 300
        button("normal").textContent = r.Strength + " %"
        button("automatic").setAttribute("aria-pressed", String(r.Automatic))
        button("automatic").textContent = r.Automatic ? "Auto" : "Manuel"
        button("contain").setAttribute("aria-pressed", String(r.Contain))
        button("contain").textContent = r.Contain ? "Libérer l’expansion" : "Bloquer l’expansion"
        this.chart()
    }

    private chart() {
        const first = this.samples[0]?.ticks ?? 0
        const span = Math.max(60, this.frame.Ticks - first)
        const opening = this.frame.Regulation.Opening
        const points = [...this.samples, {ticks: this.frame.Ticks, count: this.frame.Cells.length}]
        const sizes = points.map(p => p.count)
        if (opening) sizes.push(opening)
        const low = Math.max(0, Math.min(...sizes) - 12)
        const high = Math.max(...sizes) + 12
        const x = (t: number) => (240 * (t - first)) / span
        const y = (n: number) => 51 - ((n - low) * 48) / (high - low)
        const path = "M" + points.map(p => x(p.ticks) + " " + y(p.count)).join("L")
        node("curve").setAttribute("d", path)
        node("fill").setAttribute("d", path + "V54H0Z")
        node("base").setAttribute("d", opening ? "M0 " + y(opening) + "H240" : "")
        node("interval").textContent = "Surface · " + seconds(span) + " s"
    }
}
