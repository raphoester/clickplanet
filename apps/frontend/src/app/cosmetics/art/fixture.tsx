// Standalone, offline review sheet. Run with vite-node as documented in docs/cosmetic-art.md.
import {readFileSync} from "node:fs"
import {renderToStaticMarkup} from "react-dom/server"
import {t, translator} from "../../../i18n/page.ts"
import {emotePacks} from "../../chat/emotes.ts"
import {nameOf} from "../collection/catalog.ts"
import {cosmeticSets} from "../cosmeticSets.ts"
import {NameplateArt, EmoteArt, SupporterPin} from "./index.ts"
import {renderArt} from "../renderArt.tsx"
import TitleBadge from "../../titles/TitleBadge.tsx"
import titles from "../../titles/Titles.css?raw"
import renderer from "../renderArt.css?raw"
import tokens from "@clickplanet/ui/tokens.css?raw"
import gameTokens from "../../../tokens.css?raw"
import pills from "@clickplanet/globe/clickPlates.css?raw"
import tags from "../../tags/PlayerTag.css?raw"
import enamel from "./Enamel.css?raw"
import plates from "./NameplateArt.css?raw"
import fixture from "./fixture.css?raw"

const sets = Object.values(cosmeticSets)
const flags = new Map<string, string>()
for (const {country} of sets) {
    if (country) flags.set(country, readFileSync(`static/countries/svg/${country}.svg`, "base64"))
}
const designs = [
    ...sets.map(({country, frame}) => [frame.id, nameOf(frame.id), country === "pl" ? "AleksandraZnadBałtyku" : "Mira", "ltr", country ?? "pl"]),
    ["frame.orbit", "Orbit", "Mira"],
    ["nameplate.solar", "Sunwing", "Raphaël"],
    ["nameplate.aurora", "Polar ice", "Krzysztof"],
    ["nameplate.tidal", "Tidal", "أميرةالعالمالواسعالواسع", "rtl"],
    ["frame.demo", "Demo", "Mira"],
    ["frame.season-0", "Season 0", "A"],
    ["frame.season-2", "Season 2", "Anastasia"],
]

function Flag({code = "pl"}: {code?: string}) {
    return <img className="fixture-flag" src={`data:image/svg+xml;base64,${flags.get(code)}`} alt={translator().country(code)}/>
}

function Identity({code}: {code?: string}) {
    return <>
        <Flag code={code}/>
        <span>Mira<small>Defender</small></span>
    </>
}

function Tag({design, name, code}: {design: string, name: string, code?: string}) {
    return <span className="click-plate player-tag">
        <NameplateArt design={design} size="tag">
            <span className="player-tag-flag"><Flag code={code}/></span>
            <TitleBadge size={14} title={{
                id: "fish_terminator", name: "Fish Terminator",
                rank: {trackId: "fish", trackName: "Fish", number: 3, count: 4},
            }}/>
            <bdi className="player-tag-name">{name}</bdi>
        </NameplateArt>
    </span>
}

export function Fixture() {
    return <main>
        <h1>Planet collection</h1>
        <section>
            {designs.map(([id, label, name, dir, code]) => <figure key={id}>
                <NameplateArt design={id} size="showcase"><Identity code={code}/></NameplateArt>
                <div className="fixture-row" dir={dir}>
                    <Tag name={name} design="" code={code}/>
                    <Tag name={name} design={id} code={code}/>
                </div>
                <figcaption>{label}</figcaption>
            </figure>)}
        </section>
        <h2>Season pins</h2>
        <div className="fixture-row">
            {[0, 1, 2].map(n => <span key={n}><SupporterPin season={`season-${n}`}/> Season {n}</span>)}
        </div>
        <h2>Reactions</h2>
        <section>
            {emotePacks.map(({id, emotes}) => <article key={id}>
                <h3>{nameOf(id)}</h3>
                <div className="fixture-reactions">
                    {emotes.map(({reaction, label}) =>
                        <span key={reaction} role="img" aria-label={t(label)}>
                            <EmoteArt design={id} reaction={reaction}/>
                        </span>)}
                </div>
            </article>)}
        </section>
        <h2>Long names</h2>
        <section>
            <figure dir="rtl">
                {renderArt({itemId: "nameplate.aurora", size: "showcase", player: {displayName: "أميرةالعالمالواسعالواسع", flag: <Flag/>}})}
            </figure>
            <figure>
                {renderArt({itemId: "frame.pl", size: "showcase", player: {displayName: "AleksandraZnadBałtyku", flag: <Flag/>}})}
            </figure>
            <figure dir="rtl">
                {renderArt({itemId: "frame.pw", size: "showcase", player: {displayName: "أميرةالعالمالواسعالواسع", flag: <Flag code="pw"/>}})}
            </figure>
            <figure dir="rtl">
                <NameplateArt design="frame.orbit" size="showcase"><Flag/><bdi>أميرةالعالمالواسعالواسع</bdi></NameplateArt>
            </figure>
        </section>
    </main>
}

process.stdout.write(`<!doctype html><html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Planet collection</title><style>${[tokens, gameTokens, pills, tags, titles, enamel, plates, renderer, fixture].join("\n")}</style>
<body>${renderToStaticMarkup(<Fixture/>)}</body></html>\n`)
