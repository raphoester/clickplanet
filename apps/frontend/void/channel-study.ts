// Compare the same 100 seeds at each point, for both targeting models.
export {}

const node = (id: string) => document.getElementById(id)!
const [header, ...lines] = node("data").textContent!.trim().split("\n")
const columns = header.split(",")
const records = lines.map(line => {
    const row = line.split(",")
    const value = (key: string) => Number(row[columns.indexOf(key)])
    return {
        style: row[columns.indexOf("style")],
        effort: value("effort"),
        seed: value("seed"),
        landing: value("landings_6s"),
        gap: value("first_gap_s"),
        occupied: ["gb_6s", "gb_30s", "gb_final"].map(value),
    }
})
const groups = Array.from({length: 6}, (_, i) =>
    ["focused", "mixed"].map(style => records.filter(t => t.effort === 10 * i && t.style === style)),
)
const section = node("shore-results")
const tabs = Array.from(section.querySelectorAll("button"))
const legend = Array.from(section.querySelectorAll(".legend span"))
const chart = section.querySelector(".bars")!

function draw(i: number) {
    for (const [j, tab] of tabs.entries()) tab.setAttribute("aria-pressed", String(j === i))
    chart.replaceChildren()
    for (const [n, pair] of groups.entries()) {
        const bar = document.createElement("div")
        bar.className = "bar"
        const labels = pair.map((team, j) => {
            const clear = team.filter(t => t.occupied[i] === 0).length
            const ink = document.createElement("i")
            const value = document.createElement("b")
            ink.style.height = clear + "%"
            value.textContent = String(clear)
            ink.append(value)
            bar.append(ink)
            return legend[j].textContent + " " + clear + " %"
        })
        const count = document.createElement("span")
        count.textContent = String(n)
        bar.setAttribute("role", "img")
        bar.setAttribute("aria-label", n + " défenseur" + (n > 1 ? "s" : "") +
            " au départ. Côte libre après " + tabs[i].textContent + ". " + labels.join(". "))
        bar.append(count)
        chart.append(bar)
    }
}
tabs.forEach((tab, i) => tab.onclick = () => draw(i))
draw(2)

const [group, mixed] = groups[2]
const cut = group.filter(t => t.gap > 0 && t.gap <= 30).length
const saved = group.filter(t => t.occupied[2] === 0).length
const mixedSaved = mixed.filter(t => t.occupied[2] === 0).length
node("outcome").textContent =
    "À deux, les défenseurs coordonnés ont coupé toutes les liaisons directes en 30 secondes ou moins dans " +
    cut + " parties sur 100. Après deux minutes, la côte britannique et ses îles étaient libres dans " +
    saved + " parties sur 100 en visée coordonnée et " + mixedSaved + " sur 100 en visée mixte."

function replay(id: string, seed: number) {
    const query = new URLSearchParams({
        scenario: "channel", players: "10", effort: "20", pattern: "rally",
        style: "focused", seed: String(seed), speed: "2", until: "120",
    })
    node(id).setAttribute("href", "ClickPlanet-Void-Manche.html?" + query)
}

// Derive the paired replays again after a balance change. Only compare
// runs with the same landing count and time of the first full break.
for (const a of group) {
    if (!a.occupied[2] || a.gap <= 6) continue
    const b = group.find(t => !t.occupied[2] && t.landing === a.landing && t.gap === a.gap)
    if (!b) continue
    node("story").textContent = "Une coupure à " + a.gap.toLocaleString("fr") + " secondes, deux issues"
    node("narrative").textContent =
        "Dans les deux parties, " + a.landing + " filaments débarquent, puis le dernier lien direct casse. " +
        "Observe les secours ou interviens pour changer la suite."
    replay("resist", a.seed)
    replay("clear", b.seed)
    node("comparison").hidden = false
    break
}
