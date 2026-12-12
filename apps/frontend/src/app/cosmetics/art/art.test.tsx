// @vitest-environment jsdom
import {readFileSync} from "node:fs"
import {URL} from "node:url"
import {cleanup, render, screen} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"
import {EmoteArt, NameplateArt, ProfileArt, SupporterPin} from "./index.ts"

const styles = ["Enamel.css", "NameplateArt.css"]
    .map(file => readFileSync(new URL(file, import.meta.url), "utf8")).join("\n")

const designs = ["nameplate.solar", "nameplate.aurora", "nameplate.tidal", "nameplate.pl"]
const frames = ["frame.orbit", "frame.pl", "frame.season-2", "frame.demo"]
const reactions = [0, 1, 2, 3] as const
const name = "أميرةالعالمالواسعالواسع"
const identity = <>
    <span role="img" aria-label="Poland"/>
    <span role="img" aria-label="Defender"/>
    <bdi>{name}</bdi>
</>

afterEach(cleanup)

describe("cosmetic art", () => {
    it("only creates a rim reflection on the pointed tag, dock or try-on when motion is allowed", () => {
        const {container} = render(<>
            <style>{styles}</style>
            <span className="click-plate player-tag">
                <NameplateArt design="nameplate.solar" size="tag">{identity}</NameplateArt>
            </span>
        </>)
        const sheet = container.querySelector("style")!.sheet!
        const media = Array.from(sheet.cssRules).filter((rule): rule is CSSMediaRule => rule.type === CSSRule.MEDIA_RULE)
        const edges = media.flatMap(group => Array.from(group.cssRules)
            .filter((rule): rule is CSSStyleRule => rule.type === CSSRule.STYLE_RULE && rule.cssText.includes("cosmetic-edge"))
            .map(rule => ({condition: group.media.mediaText, rule})))
        expect(edges).toHaveLength(1)
        const {condition, rule} = edges[0]
        expect(condition).toBe("(prefers-reduced-motion: no-preference)")
        expect(rule.style.animation).toContain("var(--endless, running)")
        expect(rule.style.getPropertyValue("pointer-events")).toBe("none")
        const selector = rule.selectorText.replace(/::after$/, "")
        const rail = container.querySelector(".cosmetic-rails")!
        const tag = container.querySelector(".player-tag")!
        expect(getComputedStyle(rail).overflow).toBe("hidden")
        for (const active of ["player-tag--pointed", "dock-tag", "collection-tag"]) {
            expect(rail.matches(selector)).toBe(false)
            tag.classList.add(active)
            expect(rail.matches(selector)).toBe(true)
            tag.classList.remove(active)
        }
    })

    it.each(designs)("keeps the full %s ornament behind the identity, outside flex sizing and hit testing", design => {
        const {container} = render(<>
            <style>{styles}</style>
            <span className="click-plate player-tag">
                <NameplateArt design={design} size="tag">{identity}</NameplateArt>
            </span>
        </>)
        const pill = container.querySelector(".player-tag")!
        const trim = pill.querySelector("[aria-hidden]")!
        expect(getComputedStyle(trim).position).toBe("absolute")
        expect(getComputedStyle(trim).zIndex).toBe("-1")
        expect(getComputedStyle(trim).pointerEvents).toBe("none")
        expect(getComputedStyle(trim).overflow).not.toBe("hidden")
        expect(trim.querySelector("defs, [id], animate, text, [tabindex]")).toBeNull()
        const ends = trim.querySelectorAll(".cosmetic-end")
        expect(ends).toHaveLength(2)
        for (const end of ends) expect(getComputedStyle(end).inlineSize).toBe("28px")
        expect(getComputedStyle(ends[1]).transform).toBe("scaleX(-1)")
        expect(getComputedStyle(trim.querySelector(".cosmetic-finial")!).inlineSize).toBe("44px")
        for (const svg of trim.querySelectorAll("svg")) expect(svg.getAttribute("focusable")).toBe("false")
        expect(pill.children).toHaveLength(4)
        expect(screen.getByText(name).parentElement).toBe(pill)
        expect(screen.getByRole("img", {name: "Poland"}).parentElement).toBe(pill)
        expect(screen.getByRole("img", {name: "Defender"}).parentElement).toBe(pill)
    })

    it("gives each tag its own wings, crest, rails and fallback rim", () => {
        const {container} = render(<>
            <style>{styles}</style>
            {designs.map(design => <NameplateArt key={design} design={design} size="tag">{identity}</NameplateArt>)}
        </>)
        const trims = [...container.querySelectorAll(".cosmetic-trim")]
        for (const part of [".cosmetic-end", ".cosmetic-finial"]) {
            const shapes = trims.map(trim => trim.querySelector(`${part} path`)!.getAttribute("d"))
            expect(new Set(shapes).size).toBe(designs.length)
        }
        for (const edge of ["--trim-top", "--trim-bottom", "--trim-rim"]) {
            const colors = trims.map(trim => getComputedStyle(trim).getPropertyValue(edge))
            expect(colors).not.toContain("")
            expect(new Set(colors).size).toBe(designs.length)
        }
    })

    it.each([...designs, ...frames])("keeps the name and earned title accessible inside %s", design => {
        const {container} = render(design.startsWith("frame.")
            ? <ProfileArt design={design}>{identity}</ProfileArt>
            : <NameplateArt design={design} size="showcase">{identity}</NameplateArt>)
        expect(screen.getByText(name).closest("[aria-hidden]")).toBeNull()
        expect(screen.getAllByRole("img").map(icon => icon.getAttribute("aria-label"))).toEqual(["Poland", "Defender"])
        expect(container.querySelector("svg")).not.toBeNull()
        for (const svg of container.querySelectorAll("svg")) {
            expect(svg.closest('[aria-hidden="true"]')).not.toBeNull()
            expect(svg.getAttribute("focusable")).toBe("false")
        }
        expect(container.querySelector("text, title, foreignObject, button, [tabindex]")).toBeNull()
    })

    it("renders a decorative pin for the same edition as its matching frame", () => {
        for (const season of ["demo", "season-0", "season-1", "season-2", "2"]) {
            const {container} = render(<>
                <ProfileArt design={`frame.${season}`}>Mira</ProfileArt>
                <SupporterPin season={season}/>
            </>)
            const pin = container.querySelector("svg.cosmetic-pin")!
            expect(pin.getAttribute("aria-hidden")).toBe("true")
            expect(pin.textContent).toBe("")
            const frame = container.querySelector(".cosmetic-frame")!
            expect([...pin.classList].filter(c => frame.classList.contains(c))).toHaveLength(2)
        }
    })

    it("draws eight distinct reactions, leaving their labels to the host", () => {
        const pictures = ["emotes.rivals", "emotes.pl"].flatMap(design => reactions.map(reaction => {
            const {container} = render(<EmoteArt design={design} reaction={reaction}/>)
            const sticker = container.querySelector("svg")!
            expect(sticker.getAttribute("aria-hidden")).toBe("true")
            expect(sticker.textContent).toBe("")
            return [...sticker.querySelectorAll("path")].map(path => path.getAttribute("d")).join(" ")
        }))
        expect(new Set(pictures).size).toBe(8)
    })

    it.each(["", "unknown", "frame.", "frame.unknown", "__proto__", "toString"])("leaves an unknown %j plain", design => {
        const {container} = render(<>
            <NameplateArt design={design} size="showcase">Ana</NameplateArt>
            <NameplateArt design={design} size="tag">Bo</NameplateArt>
            <ProfileArt design={design}>Mira</ProfileArt>
            <SupporterPin season={design}/>
            <EmoteArt design={design} reaction={0}/>
            <EmoteArt design="emotes.pl" reaction={4 as 0}/>
        </>)
        expect(container.innerHTML).toBe("AnaBoMira")
    })

    it("resolves every paint and mirrored shape within its own copy, even across React roots", () => {
        const copies = <>
            {designs.map(design => <NameplateArt key={design} design={design} size="showcase">Ana</NameplateArt>)}
            {frames.map(design => <ProfileArt key={design} design={design}>Bo</ProfileArt>)}
            <SupporterPin season="season-2"/>
            <EmoteArt design="emotes.pl" reaction={1}/>
        </>
        const first = render(<>{copies}{copies}</>)
        const second = render(copies)
        const ids = [...document.querySelectorAll("[id]")].map(element => element.id)
        expect(new Set(ids).size).toBe(ids.length)
        first.unmount()
        for (const art of second.container.querySelectorAll(".cosmetic-enamel")) {
            const references = [...art.innerHTML.matchAll(/(?:url\(#|href="#)([^")]+)/g)]
            expect(references.length).toBeGreaterThan(0)
            for (const [, id] of references) expect(art.contains(document.getElementById(id))).toBe(true)
        }
    })
})
