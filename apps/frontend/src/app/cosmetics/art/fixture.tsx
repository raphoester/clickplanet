// Standalone, offline review sheet. Run with vite-node as documented in docs/cosmetic-art.md.
import {renderToStaticMarkup} from "react-dom/server"
import {NameplateArt, ProfileArt, EmoteArt, SupporterPin} from "./index.ts"
import {renderArt} from "../renderArt.tsx"
import TitleBadge from "../../titles/TitleBadge.tsx"
import titles from "../../titles/Titles.css?raw"
import renderer from "../renderArt.css?raw"
import tokens from "@clickplanet/ui/tokens.css?raw"
import pills from "@clickplanet/globe/clickPlates.css?raw"
import tags from "../../tags/PlayerTag.css?raw"
import enamel from "./Enamel.css?raw"
import plates from "./NameplateArt.css?raw"
import frames from "./ProfileArt.css?raw"
import fixture from "./fixture.css?raw"

const designs = [
    ["solar", "Sunwing"],
    ["aurora", "Polar ice"],
    ["tidal", "Tidal"],
    ["pl", "Poland"],
]

function Flag() {
    return <span className="fixture-flag" role="img" aria-label="Poland"/>
}

function Identity() {
    return <>
        <Flag/>
        <span>Mira<small>Defender</small></span>
    </>
}

function Tag({design, name}: {design: string, name: string}) {
    return <span className="click-plate player-tag">
        <NameplateArt design={design} size="tag">
            <span className="player-tag-flag"><Flag/></span>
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
            {designs.map(([id, name]) => <figure key={id}>
                <NameplateArt design={`nameplate.${id}`} size="showcase"><Identity/></NameplateArt>
                <figcaption>{name}</figcaption>
            </figure>)}
        </section>
        <h2>Map tags</h2>
        <section>
            {designs.map(([id, label], index) => {
                const name = ["Raphaël", "Krzysztof", "أميرةالعالمالواسعالواسع", "AleksandraZnadBałtyku"][index]
                return <article key={id}>
                    <h3>{label}</h3>
                    <div className="fixture-row" dir={index === 2 ? "rtl" : "ltr"}>
                        <Tag name={name} design=""/>
                        <Tag name={name} design={`nameplate.${id}`}/>
                    </div>
                </article>
            })}
        </section>
        <h2>Profile frames and season pins</h2>
        <div className="fixture-row">
            {["orbit", "pl", "season-2"].map(id =>
                <ProfileArt key={id} design={`frame.${id}`}><Flag/><bdi>Mira</bdi></ProfileArt>)}
        </div>
        <div className="fixture-row">
            {[0, 1, 2].map(n => <span key={n}><SupporterPin season={`season-${n}`}/> Season {n}</span>)}
        </div>
        <h2>Reactions</h2>
        <section>
            {["rivals", "pl"].map(id => <article key={id}>
                <h3>{id === "pl" ? "Poland" : "Rivals"}</h3>
                <div className="fixture-reactions">
                    {([0, 1, 2, 3] as const).map(reaction =>
                        <span key={reaction} role="img" aria-label={["Celebrate", "Defeat", "Truce", "Betrayal"][reaction]}>
                            <EmoteArt design={`emotes.${id}`} reaction={reaction}/>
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
                {renderArt({itemId: "nameplate.pl", size: "showcase", player: {displayName: "AleksandraZnadBałtyku", flag: <Flag/>}})}
            </figure>
        </section>
    </main>
}

process.stdout.write(`<!doctype html><html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Planet collection</title><style>${[tokens, pills, tags, titles, enamel, frames, plates, renderer, fixture].join("\n")}</style>
<body>${renderToStaticMarkup(<Fixture/>)}</body></html>\n`)
