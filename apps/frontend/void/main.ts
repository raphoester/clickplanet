import {boot, command, type Frame} from "./engine"
import {Desk} from "./live"
import {crossingGuide} from "./filaments"
import {Front, country} from "./render"
import {bindMap, describeCell} from "./controls"

const element = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T
function input(id: "others" | "effort"): HTMLInputElement
function input(id: string): HTMLInputElement | HTMLSelectElement
function input(id: string) {
    return element<HTMLInputElement | HTMLSelectElement>(id)
}
const settings = element<HTMLDialogElement>("settings"),
    won = element<HTMLDialogElement>("won")
const mission: Record<string, string> = {
    outbreak:
        "Une spore traverse l’Atlantique. Au bout de 15 s, attaque les deux foyers. Tu as 30 s avant la reprise de l’expansion.",
    contact: "Un jeune cœur n’a plus qu’un point d’énergie. Ouvre une brèche, détruis les lobes dorés et frappe le centre.",
    artery: "Deux cœurs partagent leurs réserves. Réduis le débit en coupant les cases au milieu de l’artère.",
    embryo: "Un embryon se forme au bout de l’artère. Interromps sa croissance avant que le cercle doré se referme.",
    campaign: "Détruis les cœurs avant qu’ils se multiplient ou observe la progression en accéléré.",
    channel: "Isole la rive anglaise avant la naissance d’un cœur. Pour obtenir du renfort, augmente l’effort et choisis les attaques coordonnées. Tes alliés viseront les ancrages dorés.",
}
const scenarios = [...document.querySelectorAll<HTMLButtonElement>("[data-mode]")]
const query = new URLSearchParams(location.search)
const requested = query.get("scenario")
const defaultGroup = (scenario: string) => (scenario === "contact" ? 0 : 12)
const seed = /^\d{1,9}$/.test(query.get("seed") ?? "") ? Number(query.get("seed")) : 42
const stopTick = /^\d{1,6}$/.test(query.get("until") ?? "") ? Number(query.get("until")) * 4 : 0
const intervention = /^([1-9]\d{0,4})=(\d{2,3})$/.exec(query.get("retune") ?? "")
const instructions = "Frappe 3 fois la même case du bord avant qu’elle guérisse."
const template = () => ({
    others: input("others").valueAsNumber,
    effort: input("effort").valueAsNumber,
    hearts: Number(input("hearts").value),
    tactics: input("tactics").value,
    pattern: input("pattern").value,
    speed: Number(input("speed").value),
})

async function main() {
    const {area, flags} = await boot()
    const canvas = element<HTMLCanvasElement>("world")
    const beat = element("beat")
    const front = new Front(canvas, area, flags, element("panel"))
    let mode = requested && Object.hasOwn(mission, requested) ? requested : document.documentElement.dataset.scenario ?? "outbreak"
    const regulated = () => mode === "outbreak" || mode === "channel"
    let selection = mode
    // The exported CSV uses the same names. A saved trial can be replayed
    // with query parameters, then interrupted with a real player's strikes.
    input("others").value = String(defaultGroup(mode))
    if (mode === "outbreak") input("effort").value = "40"
    if (mode === "channel") input("effort").value = "0"
    for (const [param, key] of Object.entries({
        players: "others",
        effort: "effort",
        style: "tactics",
        pattern: "pattern",
        speed: "speed",
        hearts: "hearts",
    })) {
        const value = query.get(param)
        const field = input(key)
        if (!value) continue
        if (field instanceof HTMLSelectElement) {
            if ([...field.options].some(o => o.value === value)) field.value = value
        } else if (/^\d+$/.test(value) && Number(value) <= Number(field.max)) field.value = value
    }
    let fixedGroup = query.has("players")
    let editedGroup = false
    let editedEffort = false
    let current = template()
    let s: Frame
    let paused = false
    let waiting = true
    let stopped = false
    let order: {tick: number; strength: number} | undefined
    let elapsed = 0,
        last = 0,
        previousDraw = 0,
        now = 0
    let dirty = true,
        toastUntil = 0
    const desk = new Desk({
        layout: () => {
            front.fit()
            aim(0)
            dirty = true
        },
        tune: (strength, automatic, contain) => {
            order = undefined
            sync(command("tune", strength, Number(automatic), Number(contain), Number(paused)))
        },
        speed: speed => {
            current.speed = speed
            input("speed").value = String(speed)
            last = 0
        },
        stop: () => {
            stopped = true
            pause(false)
            sync(command("stop"))
        },
    })

    function info(text: string) {
        const toast = element("toast")
        toast.textContent = text
        toast.hidden = false
        toastUntil = performance.now() + 1900
    }

    const aim = (id: number) => describeCell(front, id)

    function guidance() {
        if (s.Regulation.Remaining) return s.Regulation.SporeIn ? "Une spore se détache du foyer." : "Deux foyers. Prépare la riposte."
        if (s.Regulation.Counter) return "Le Void se défend. Perce le bord et attaque ses cœurs."
        if (!s.Hearts.length) return "Le tissu se nécrose. Surveille les embryons."
        const exposed = s.Cells.find(c => c.ID === c.Core && c.Open)
        if (exposed) {
            if (exposed.HP === 1) return "Un dernier coup détruira ce cœur !"
            return "Centre exposé ! Chaque coup retire un point d’énergie au cœur."
        }
        const orphan = s.Cells.find(c => c.Dying)
        if (orphan) return "Fragment isolé · " + Math.ceil(orphan.Dying * 1.5) + " s pour empêcher la reconnexion."
        if (s.Filaments?.length) {
            if (!s.Power && !s.Regulation.Contain) return "Le Void sommeille. Les clics sur la carte le réveillent."
            if (s.Tokens < 3 && mode === "channel") return "Pour avoir du renfort, augmente l’effort dans Simulation."
            return crossingGuide(s)
        }
        const egg = s.Cells.find(c => c.Gestation)
        if (egg) return "Éclosion à " + egg.Gestation + " % · Attaque la poche ou son cœur."
        if (s.Transfers?.length) return "Le cœur assiégé reçoit des renforts par l’artère."
        if (front.camera.zoom < 20 && s.Cells.length > 110) return "Zoome sur le bord noir pour viser les boucliers."
        if (!s.You.Saved) return instructions
        if (s.Cells.some(c => c.Core && c.Open)) return "Vise les boucliers dorés pour dégager le cœur."
        return s.Hearts.length === 1
            ? "Creuse une brèche jusqu’au cœur."
            : "Une coupure bloque les transferts entre les cœurs."
    }

    function sync(frame: Frame, reset = false) {
        const old = s
        s = frame
        front.set(s, now, reset)
        if (reset && !s.Filaments?.length) front.resize()
        const ready = waiting && regulated() && s.Cells.length > 0
        element("launch").hidden = !ready
        desk.sync(s, reset, current.speed, ready)
        const scheduled = element("scheduled")
        scheduled.hidden = !order
        if (order)
            scheduled.textContent =
                "Rejeu · " + order.strength + " % dans " + Math.ceil((order.tick - s.Ticks) / 4) + " s"
        const n = s.Hearts.length
        const count = s.Cells.length
        element("status").textContent =
            n + (n > 1 ? " cœurs" : " cœur") + " · " + count + (count > 1 ? " cases" : " case")
        element("saved").textContent = String(s.You.Saved)
        element("amount").textContent = String(Math.floor(s.Tokens + 1e-8))
        element("meter").style.transform = "scaleX(" + Math.min(1, s.Tokens / 60) + ")"
        const dry = s.Tokens + 1e-8 < 1
        element("refill").textContent = dry ? "Dans " + Math.ceil((1 - s.Tokens) / 0.4) + " s" : "+0,4 / s"
        document.querySelector(".balance")!.classList.toggle("dry", dry)
        const dying = s.Cells.find(c => c.Dying)
        element("guide").textContent = guidance()
        element("guide").hidden = !count
        if (reset && s.Filaments?.length) front.resize()
        if (!reset && old) {
            if (old.Regulation.Remaining || s.Regulation.Remaining) {
                if (!s.Regulation.Remaining) element("toast").hidden = true
            } else if (n > old.Hearts.length) info("Un nouveau cœur vient d’éclore")
            else if (n < old.Hearts.length && count) info("Cœur détruit")
            else if (dying && !old.Cells.some(c => c.Dying)) info("Artère sectionnée")
            else if (old.Cells.some(c => c.Dying) && !dying && count >= old.Cells.length) info("Le Void s’est reconnecté")
        }
        aim(front.aim)
        dirty = true
        if (!count && !won.open) {
            element("outcome").textContent = stopped ? "Invasion interrompue" : "Le Void a disparu"
            element("result").textContent = stopped
                ? "La régie a libéré la carte. Aucune victoire n’est attribuée."
                : "Les drapeaux sont rétablis. " +
                  s.You.Saved +
                  " libération" +
                  (s.You.Saved > 1 ? "s" : "") +
                  " à ton actif en " +
                  duration() +
                  "."
            won.showModal()
        }
    }

    function duration() {
        const t = Math.floor(s.Ticks / 4)
        return Math.floor(t / 60) + " min " + String(t % 60).padStart(2, "0") + " s"
    }

    function pause(on: boolean) {
        paused = on
        const r = s.Regulation
        if (r.Origin && s.Cells.length && r.Paused !== on) {
            sync(command("tune", r.Strength, Number(r.Automatic), Number(r.Contain), Number(on)))
        }
        last = 0
        element("hold").hidden = !on
        element("clock")
            .querySelector("use")!
            .setAttribute("href", on ? "#play" : "#pause")
        element("clock").setAttribute("aria-label", on ? "Reprendre" : "Pause")
        element("clock").title = (on ? "Reprendre" : "Pause") + " (espace)"
        dirty = true
    }

    function reset(intro = false) {
        if (won.open) won.close()
        elapsed = now = previousDraw = 0
        // Keep the teaching encounter intact while the player reads the map.
        // Other scenes start immediately so the lab can run unattended.
        stopped = false
        order = undefined
        if (regulated() && intervention) {
            const strength = Number(intervention[2])
            if (strength >= 50 && strength <= 200) order = {tick: ((mode === "outbreak" ? 15 : 0) + Number(intervention[1])) * 4, strength}
        }
        waiting = mode === "contact" || (regulated() && intro)
        element("begin-label").textContent = mode === "channel" ? "Défendre la côte anglaise" : "Déclencher l’éruption"
        element("begin-hint").textContent = mode === "channel"
            ? "Frappe 3 fois un point doré pour couper son filament."
            : "Deux continents. 15 s avant la riposte."
        element("toast").hidden = true
        sync(
            command(
                "start",
                mode,
                current.others,
                current.effort,
                current.tactics,
                current.pattern,
                seed,
                current.hearts
            ),
            true
        )
        pause(false)
        if (regulated()) {
            const strength = Number(query.get("strength"))
            if (query.has("auto") || query.has("strength")) {
                sync(
                    command(
                        "tune",
                        Number.isInteger(strength) && strength >= 50 && strength <= 200 ? strength : 100,
                        Number(!["0", "false"].includes(query.get("auto") ?? "")),
                        0,
                        0
                    )
                )
            }
            if (query.has("desk") || order) desk.open(true)
        }
    }

    function begin() {
        waiting = false
        last = 0
        pause(false)
        sync(s)
    }

    element("erupt").onclick = begin

    function attack(id: number) {
        if (!id || paused || settings.open || won.open) return
        const cell = front.cells.get(id)
        if (!cell) return
        if (s.Regulation.Remaining) {
            if (waiting) begin()
            else info("Aucun clic dépensé pendant l’éruption")
            return
        }
        if (!cell.Open) {
            info(cell.Core === id ? "Détruis les lobes qui protègent ce cœur" : "Commence par le bord du Void")
            return
        }
        if (s.Tokens + 1e-8 < 1) {
            info("Tes clics se rechargent")
            return
        }
        const frame = command("strike", id)
        if (frame) {
            waiting = false
            sync(frame)
        }
    }

    function labels() {
        element("population").textContent = input("others").value
        element("commitment").textContent = input("effort").value + " %"
        input("effort").disabled = input("others").valueAsNumber === 0
        input("tactics").disabled = input("effort").disabled || input("effort").valueAsNumber === 0
        input("pattern").disabled = input("effort").disabled
        element("mission").textContent = mission[selection]
        element("opening").hidden = selection !== "campaign"
        element("apply").textContent =
            selection !== mode || !s.Cells.length
                ? "Lancer ce scénario"
                : Number(input("hearts").value) !== current.hearts && mode === "campaign"
                  ? "Relancer l’invasion"
                  : input("pattern").value !== current.pattern
                    ? "Relancer avec ce rythme"
                    : "Reprendre"
        for (const btn of scenarios) btn.setAttribute("aria-pressed", String(btn.dataset.mode === selection))
    }

    function configure() {
        selection = mode
        editedGroup = false
        editedEffort = query.has("effort")
        for (const [k, v] of Object.entries(current)) input(k).value = String(v)
        labels()
        const boxes = element("losses")
        boxes.replaceChildren()
        for (const [code, n] of Object.entries(s.Occupied).sort((a, b) => b[1] - a[1])) {
            const tag = document.createElement("span")
            tag.title = country(code) + " · " + n + " cases occupées"
            const icon = flags.get(code)?.cloneNode() as HTMLImageElement | undefined
            if (icon) {
                icon.alt = country(code)
                tag.append(icon)
            }
            tag.append("−" + n)
            boxes.append(tag)
        }
        element("timer").textContent = duration()
        const delta = s.Cells.length - s.Started
        element("change").textContent = s.Regulation.Remaining
            ? "Éruption · " + s.Cells.length + " cases occupées"
            : delta === 0
              ? "Front stable · " + s.Started + " cases"
              : "Le Void a " +
                (delta > 0 ? "gagné " : "perdu ") +
                Math.abs(delta) +
                (Math.abs(delta) === 1 ? " case" : " cases") +
                (mode === "outbreak" ? " depuis la riposte." : " depuis le début.")
        const rate = Math.round((s.Players.Strikes / Math.max(1, s.Players.Clicks)) * 100)
        element("figures").textContent =
            s.Players.Strikes +
            " frappes sur " +
            s.Players.Clicks +
            " clics (" +
            rate +
            " %) · " +
            s.Power.toLocaleString("fr", {maximumFractionDigits: 1}) +
            " clics/s sur la carte · " +
            s.Players.Saved +
            (s.Players.Saved > 1 ? " libérations" : " libération") +
            " · " +
            s.Started +
            " cases au départ."
        settings.showModal()
        settings.scrollTop = 0
    }

    settings.onclose = () => {
        last = 0
        if (!s.Cells.length && !won.open) won.showModal()
    }
    settings.querySelector<HTMLButtonElement>(".dismiss")!.onclick = () => settings.close()
    settings.oninput = e => {
        if (e.target === input("others")) editedGroup = true
        if (e.target === input("effort")) editedEffort = true
        labels()
    }
    scenarios.forEach(
        button =>
            (button.onclick = () => {
                const previous = selection
                selection = button.dataset.mode!
                if (!editedEffort && (previous === "channel" || selection === "channel")) {
                    input("effort").value = String(selection === mode ? current.effort :
                        selection === "channel" ? 0 : selection === "outbreak" ? 40 : 20)
                }
                if (!fixedGroup && !editedGroup) input("others").value = String(defaultGroup(selection))
                labels()
            })
    )
    element("apply").onclick = () => {
        const newArrival =
            input("pattern").value !== current.pattern ||
            (selection === "campaign" && Number(input("hearts").value) !== current.hearts)
        if (editedGroup) fixedGroup = true
        current = template()
        settings.close()
        if (selection !== mode || !s.Cells.length || newArrival) {
            mode = selection
            reset()
        } else {
            waiting = false
            sync(command("configure", current.others, current.effort, current.tactics))
            pause(false)
        }
    }
    element("lab").onclick = configure
    element("clock").onclick = () => pause(!paused)
    element("resume").onclick = () => pause(false)
    element("restart").onclick = element("againGame").onclick = () => reset()
    element("another").onclick = () => {
        won.close()
        configure()
    }
    won.oncancel = e => e.preventDefault()
    const clearTouch = bindMap(canvas, front, attack, aim, () => {
        dirty = true
    })
    window.addEventListener("keydown", e => {
        if (settings.open || won.open || e.repeat) return
        if (e.code === "KeyR" && !e.metaKey && !e.ctrlKey && regulated()) element("desk").click()
        else if (e.code === "Escape") desk.open(false)
        else if (
            e.code === "Space" &&
            !(e.target instanceof HTMLButtonElement || e.target instanceof HTMLSelectElement)
        ) {
            e.preventDefault()
            if (waiting && regulated() && !paused) begin()
            else pause(!paused)
        } else if (e.code === "KeyF") element("center").click()
        else if (e.key === "+") element("in").click()
        else if (e.key === "-") element("out").click()
    })
    document.addEventListener("visibilitychange", () => {
        last = 0
    })

    function frame(time: number) {
        clearTouch(time)
        if (toastUntil && toastUntil < time) {
            element("toast").hidden = true
            toastUntil = 0
        }
        const live = !paused && !document.hidden && !settings.open && !won.open
        if (live) {
            const dt = last ? Math.min(250, time - last) : 0
            if (!waiting) elapsed += dt * current.speed
            now += dt
            while (elapsed >= 250 && s.Cells.length) {
                elapsed -= 250
                sync(command("step"))
                if (order && s.Ticks === order.tick && s.Cells.length) {
                    const r = s.Regulation
                    const power = order.strength
                    order = undefined
                    sync(command("tune", power, Number(r.Automatic), Number(r.Contain), 0))
                    info("Rejeu · puissance réglée à " + power + " %")
                }
                if (s.Ticks === stopTick && s.Cells.length && mode === requested) {
                    // Stop on the same tick as the CSV. The player can still
                    // resume, change the settings or join the fight.
                    elapsed = 0
                    pause(true)
                    configure()
                    break
                }
            }
            last = time
        } else last = 0
        if (dirty || (live && time - previousDraw > 1000 / (waiting ? 15 : 30))) {
            const phase = ((waiting ? now : s.Ticks * 250 + elapsed) % 1500) / 1500
            beat.style.transform = "scaleX(" + phase + ")"
            front.paint(now, phase, !waiting && s.Power > 0 && (!regulated() || s.Regulation.GrowthLeft > 0))
            previousDraw = time
            dirty = false
        }
        requestAnimationFrame(frame)
    }
    reset(!requested && !query.has("pause") && !stopTick)
    if (query.has("pause")) pause(true)
    element("start").hidden = true
    requestAnimationFrame(frame)
}

main().catch(error => {
    element("start").textContent = "Impossible d’ouvrir le terrain. " + error.message
    console.error(error)
})
