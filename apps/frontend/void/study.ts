// The simulator emits a fixed header, numbers and a closed vocabulary of
// identifiers. The study build rejects HTML, quoting and embedded newlines.
type Run = Record<string, string>
const node = (id: string) => document.getElementById(id)!
const select = (id: string) => node(id) as HTMLSelectElement
const value = (id: string) => Number((node(id) as HTMLSelectElement | HTMLInputElement).value)
const format = (n: number) => n.toLocaleString("fr-FR", {maximumFractionDigits: 1})
const [columns, ...lines] = node("data").textContent!.trim().split("\n")
const names = columns.split(",")
const all: Run[] = lines.map(line => Object.fromEntries(line.split(",").map((v, i) => [names[i], v])))
const rushes = all.filter(t => t.pattern === "rally")
const ordinary = all.filter(t => t.pattern !== "rally")
const opening = Number(ordinary[0].initial)
const scale = Math.ceil(Math.max(opening, ...ordinary.map(t => Number(t.final))) / 100) * 100
const position = (area: number) => (100 * area) / scale
node("surface").style.setProperty("--opening", position(opening) + "%")
node("scale").textContent = "Échelle de 0 à " + format(scale) + " cases"
const time = (t: Run) => Number(t.seconds) - 15
const wins = (t: Run) => t.won === "true"
const mean = (a: Run[]) => a.reduce((s, t) => s + Number(t.final), 0) / a.length
const percent = (a: Run[]) =>
    format((100 * a.reduce((s, t) => s + Number(t.strikes), 0)) / a.reduce((s, t) => s + Number(t.clicks), 0))
const series = ["var(--pink)", "var(--violet)", "var(--green)"]
const types = ["Sans correction", "Automatique"]
const matching = (effort: number, auto = true, power = 100, delay = 0, style = "focused") =>
    rushes.filter(
        t =>
            t.style === style &&
            Number(t.effort) === effort &&
            t.automatic === String(auto) &&
            Number(t.strength) === power &&
            Number(t.retune_after_s) === delay
    )
const quantile = (a: number[], q: number) => {
    const x = (a.length - 1) * q
    const i = Math.floor(x)
    return a[i] + (a[Math.ceil(x)] - a[i]) * (x - i)
}

// Censor a run still alive at the horizon. An early victory stays in all
// later denominators, even when it predates the scheduled intervention.
const median = (a: Run[]) => {
    const times = a
        .filter(wins)
        .map(time)
        .sort((a, b) => a - b)
    return times.length <= a.length / 2 ? "> 120 s" : format((times[a.length / 2 - 1] + times[a.length / 2]) / 2) + " s"
}
function link(t: Run) {
    const query = new URLSearchParams({
        scenario: t.scenario,
        players: t.players,
        effort: t.effort,
        seed: t.seed,
        pattern: t.pattern,
        style: t.style,
        auto: t.automatic,
        strength: t.strength,
        desk: "1",
        speed: "2",
        until: t.limit_seconds,
    })
    if (Number(t.retune_after_s)) query.set("retune", t.retune_after_s + "=" + t.retune_to)
    return "ClickPlanet-Void.html?" + query
}
function plot(groups: Run[][]) {
    const lines = [0, 25, 50, 75, 100].map(
        y => '<path d="M0 ' + y + 'h120" stroke="var(--line)" vector-effect="non-scaling-stroke"/>'
    )
    groups.forEach((g, i) => {
        const times = g
            .filter(wins)
            .map(time)
            .sort((a, b) => a - b)
        // The SVG y-axis goes down. Each human win lowers survival by one point.
        let path = "M0 0"
        times.forEach((t, n) => (path += "H" + t + "V" + (100 * (n + 1)) / g.length))
        lines.push(
            '<path d="' +
                path +
                'H120" stroke="' +
                series[i] +
                '" fill="none" stroke-width="3" vector-effect="non-scaling-stroke" ' +
                (i === 0 ? 'stroke-dasharray="6 4"' : "") +
                "/>"
        )
    })
    node("plot").innerHTML = lines.join("")
}
const seed = select("seed")
for (const t of matching(60)) seed.add(new Option(t.seed, t.seed))

function compare() {
    const effort = value("attackers")
    const delays = node("delays") as HTMLOptGroupElement
    if (effort === 40 && value("order") < 50) select("order").value = "150"
    delays.disabled = delays.hidden = effort === 40
    const selection = value("order")
    const delay = selection < 50 ? selection : 0
    const power = delay ? 100 : selection
    const trial = matching(effort, true, power, delay)
    const groups = [matching(effort, false), matching(effort), trial]
    const labels = [...types, delay ? "200 % à " + delay + " s" : power + " % au départ"]
    plot(groups)
    const read = () => {
        const t = value("slider")
        node("mark").textContent = "Après " + t + " s"
        node("cursor").style.left = (100 * t) / 120 + "%"
        const rows = groups.map((g, i) => {
            const alive = g.filter(x => !wins(x) || time(x) > t).length
            const run = g.find(x => x.seed === seed.value)!
            const label = labels[i]
            return (
                '<div style="--series:' +
                series[i] +
                '"><b>' +
                label +
                "</b><strong>" +
                alive +
                " sur " +
                g.length +
                "</strong><span><small>Médiane </small>" +
                median(g) +
                '</span><a target="_blank" rel="noopener" aria-label="Rejouer ' +
                label +
                " • essai " +
                run.seed +
                '" href="' +
                link(run) +
                '">Rejouer ↗</a></div>'
            )
        })
        node("counts").innerHTML = rows.join("")
    }
    const applied = trial.filter(t => t.retuned === "true").length
    const note = delay
        ? "La régie a pu intervenir dans " +
          applied +
          " essais sur 100. Les parties terminées avant son intervention restent comptées."
        : "La puissance choisie s’applique dès le début du combat. La vague initiale reste identique."
    node("explain").textContent = note + " L’automatisme reste actif sur la troisième courbe."
    node("slider").oninput = seed.onchange = read
    read()
}
function territory() {
    const pattern = select("pattern").value
    const groups = [20, 40, 60].map(e =>
        ordinary.filter(t => Number(t.players) === value("size") && t.pattern === pattern && Number(t.effort) === e)
    )
    node("surface").innerHTML = groups
        .map(g => {
            const values = g.map(r => Number(r.final)).sort((a, b) => a - b)
            const lo = quantile(values, 0.1),
                hi = quantile(values, 0.9),
                avg = mean(g)
            const label = "Entre " + format(lo) + " et " + format(hi) + " cases pour les 80 % centraux"
            return (
                "<div><b>" +
                g[0].effort +
                " % <small>" +
                percent(g) +
                ' % des clics</small></b><div class="track" role="img" aria-label="' +
                label +
                '" title="' +
                label +
                '"><span style="left:' +
                position(lo) +
                "%;width:" +
                position(hi - lo) +
                '%"></span><i style="left:' +
                position(avg) +
                '%"></i></div><div>' +
                format(avg) +
                " cases<small>" +
                format(lo) +
                " à " +
                format(hi) +
                "</small></div><div>" +
                g.filter(wins).length +
                " sur " +
                g.length +
                "<small>victoires humaines</small></div></div>"
            )
        })
        .join("")
    node("range").textContent =
        "À 40 % d’effort, la surface finale va de " +
        Math.min(...groups[1].map(t => Number(t.final))) +
        " à " +
        Math.max(...groups[1].map(t => Number(t.final))) +
        " cases selon la partie. Les pourcentages réalisés comptent les clics effectivement dirigés contre le Void."
}
select("attackers").onchange = select("order").onchange = compare
select("size").onchange = select("pattern").onchange = territory
compare()
territory()
node("coordination").textContent =
    "Avec 25 attaquants sur 25 et les corrections automatiques, la durée médiane du combat passe de " +
    median(matching(100, true, 100, 0, "mixed")) +
    " avec des cibles variées à " +
    median(matching(100)) +
    " quand tout le monde vise les cœurs."
node("growth").textContent =
    "Quand les 25 joueurs dépensent leurs clics ailleurs, le Void occupe en moyenne " +
    format(mean(matching(0))) +
    " cases après deux minutes, contre " +
    format(mean(matching(0, false))) +
    " sans frein automatique. Dans les deux cas, le Void peut gagner jusqu’à 60 cases en 30 secondes et continuer à s’étendre tant qu’il reste du terrain accessible."
