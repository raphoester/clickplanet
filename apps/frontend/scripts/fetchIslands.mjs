import fs from "node:fs"
import {fileURLToPath} from "node:url"

// Natural Earth names only the big islands. Wikidata knows the small ones, with their area. Its English label is at
// times the local one ("Nagjuttuuq"); the English Wikipedia's title is the name players know ("Vansittart Island").
const QUERY = `
SELECT ?i ?label ?coord ?area WHERE {
  ?i wdt:P31/wdt:P279* wd:Q23442 ;
     p:P2046/psn:P2046/wikibase:quantityAmount ?area ;
     wdt:P625 ?coord ;
     rdfs:label ?label .
  FILTER(LANG(?label) = "en")
  FILTER(?area >= 1000000)
}`

const AGENT = {"User-Agent": "map-names-generator/1.0"}
const out = fileURLToPath(new URL("./map/names/islands.json", import.meta.url))

const response = await fetch(`https://query.wikidata.org/sparql?query=${encodeURIComponent(QUERY)}`, {
    headers: {Accept: "application/sparql-results+json", ...AGENT},
})
if (!response.ok) throw new Error(`Wikidata: ${response.status} ${response.statusText}`)
const {results} = await response.json()

const byId = new Map()
for (const row of results.bindings) {
    const id = row.i.value.slice(row.i.value.lastIndexOf("/") + 1)
    const point = /^Point\(([-\d.eE]+) ([-\d.eE]+)\)$/.exec(row.coord.value)
    if (!point) continue
    const km2 = Number(row.area.value) / 1e6
    const known = byId.get(id)
    if (known && known.km2 >= km2) continue
    byId.set(id, {id, name: row.label.value, lon: Number(point[1]), lat: Number(point[2]), km2: known ? Math.max(known.km2, km2) : km2})
}

const ids = [...byId.keys()]
for (let i = 0; i < ids.length; i += 50) {
    const batch = ids.slice(i, i + 50).join("|")
    const answer = await politely(`https://www.wikidata.org/w/api.php?action=wbgetentities&props=sitelinks&sitefilter=enwiki&format=json&ids=${batch}`)
    for (const [id, entity] of Object.entries((await answer.json()).entities)) {
        const title = entity.sitelinks?.enwiki?.title
        if (title) byId.get(id).name = titleName(title)
    }
}

const islands = [...byId.values()].sort((a, b) => Number(a.id.slice(1)) - Number(b.id.slice(1)))
const lines = islands.map(({id, name, lon, lat, km2}) => `    ${JSON.stringify([id, name, Number(lon.toFixed(4)), Number(lat.toFixed(4)), Number(km2.toPrecision(4))])}`)
fs.writeFileSync(out, `{\n  "source": "Wikidata, islands of 1 km² or more with an English name, an area and a point",\n  "islands": [\n${lines.join(",\n")}\n  ]\n}\n`)
console.log(`wrote ${islands.length} islands to scripts/map/names/islands.json`)

// "Long Island, Bahamas" is Long Island, but "Mainland, Shetland" is not Mainland. Without the ʻokina, as the map had
// them: Hawaii, Oahu.
function titleName(title) {
    const plain = title.replace(/\s*\([^)]*\)$/, "").replaceAll("ʻ", "")
    const head = plain.replace(/,.*$/, "")
    return head === "Mainland" ? plain : head
}

// Wikidata answers 429 to a client in a hurry: one call a second, and its Retry-After when it asks.
async function politely(url) {
    for (let attempt = 0; attempt < 5; attempt++) {
        await new Promise((resolve) => setTimeout(resolve, 1000))
        const answer = await fetch(url, {headers: AGENT})
        if (answer.ok) return answer
        if (answer.status !== 429) throw new Error(`Wikidata: ${answer.status} ${answer.statusText}`)
        await new Promise((resolve) => setTimeout(resolve, 1000 * Number(answer.headers.get("retry-after") ?? 30)))
    }
    throw new Error(`Wikidata still refuses ${url} after 5 tries`)
}
