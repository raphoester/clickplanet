// @vitest-environment jsdom
import {readFileSync} from "node:fs"
import {URL} from "node:url"
import {cleanup, render, screen} from "@testing-library/react"
import {afterEach, describe, expect, it} from "vitest"
import {EmoteArt, NameplateArt, ProfileArt, SupporterPin} from "./index.ts"

const styles = ["Enamel.css", "NameplateArt.css"]
    .map(file => readFileSync(new URL(file, import.meta.url), "utf8")).join("\n")

const motifs = ["nameplate.solar", "nameplate.aurora", "nameplate.tidal", "frame.pl", "frame.orbit", "frame.demo"]
const designs = [...motifs, "nameplate.pl", "frame.season-2"]
const legacyFrames = ["frame.orbit", "frame.pl", "frame.season-2", "frame.demo"]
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
            {motifs.map(design => <NameplateArt key={design} design={design} size="tag">{identity}</NameplateArt>)}
        </>)
        const trims = [...container.querySelectorAll(".cosmetic-trim")]
        for (const part of [".cosmetic-end", ".cosmetic-finial"]) {
            const shapes = trims.map(trim => trim.querySelector(`${part} path`)!.getAttribute("d"))
            expect(new Set(shapes).size).toBe(motifs.length)
        }
        for (const edge of ["--trim-top", "--trim-bottom", "--trim-rim"]) {
            const colors = trims.map(trim => getComputedStyle(trim).getPropertyValue(edge))
            expect(colors).not.toContain("")
            expect(new Set(colors).size).toBe(motifs.length)
        }
    })

    it.each(designs)("keeps the name and earned title accessible inside the %s showcase", design => {
        const {container} = render(<NameplateArt design={design} size="showcase">{identity}</NameplateArt>)
        expect(screen.getByText(name).closest("[aria-hidden]")).toBeNull()
        expect(screen.getAllByRole("img").map(icon => icon.getAttribute("aria-label"))).toEqual(["Poland", "Defender"])
        expect(container.querySelector(".cosmetic-showcase .cosmetic-illustration svg")).not.toBeNull()
        for (const svg of container.querySelectorAll("svg")) {
            expect(svg.closest('[aria-hidden="true"]')).not.toBeNull()
            expect(svg.getAttribute("focusable")).toBe("false")
        }
        expect(container.querySelector("text, title, foreignObject, button, [tabindex]")).toBeNull()
    })

    it.each(legacyFrames)("still wraps a live identity for older ProfileArt callers using %s", design => {
        const {container} = render(<ProfileArt design={design}>{identity}</ProfileArt>)
        expect(screen.getByText(name).closest("[aria-hidden]")).toBeNull()
        expect(screen.getAllByRole("img")).toHaveLength(2)
        expect(container.querySelectorAll('.cosmetic-frame[aria-hidden="true"] > svg[focusable="false"]')).toHaveLength(2)
    })

    it.each(["tag", "showcase"] as const)("keeps the original Polish artwork under both ids at %s size", size => {
        const {container, rerender} = render(<NameplateArt design="frame.pl" size={size}>{identity}</NameplateArt>)
        expect(container.querySelector(".cosmetic-pl svg path")).not.toBeNull()
        const original = container.innerHTML
        rerender(<NameplateArt design="nameplate.pl" size={size}>{identity}</NameplateArt>)
        expect(container.innerHTML).toBe(original)
    })

    it("draws the planet and comet as distinct ends of Orbit at both sizes", () => {
        const {container} = render(<>
            <NameplateArt design="frame.orbit" size="showcase">Mira</NameplateArt>
            <NameplateArt design="frame.orbit" size="tag">Mira</NameplateArt>
        </>)
        for (const selector of [
            ".cosmetic-illustration.cosmetic-orbit .cosmetic-orbit-end",
            ".cosmetic-trim.cosmetic-orbit .cosmetic-end",
        ]) {
            const ends = container.querySelectorAll(selector)
            expect(ends).toHaveLength(2)
            expect(ends[0].querySelector("circle")).not.toBeNull()
            expect(ends[1].querySelector("path")).not.toBeNull()
            expect(ends[0].innerHTML).not.toEqual(ends[1].innerHTML)
        }
    })

    it.each([
        ["demo", "dusk"], ["season-0", "dawn"], ["season-1", "dusk"], ["season-2", "polar"],
        ["season.3", "dawn"], ["season_4", "dusk"], ["season5", "polar"], ["s6", "dawn"], ["2", "polar"],
    ])("matches the %s pin's enamel on the map and profile", (season, finish) => {
        const design = `frame.${season}`
        const {container} = render(<>
            <NameplateArt design={design} size="showcase">Mira</NameplateArt>
            <NameplateArt design={design} size="tag">Mira</NameplateArt>
            <ProfileArt design={design}>Mira</ProfileArt>
            <SupporterPin season={season}/>
        </>)
        const pin = container.querySelector("svg.cosmetic-pin")!
        expect(pin.getAttribute("aria-hidden")).toBe("true")
        expect(pin.textContent).toBe("")
        for (const part of ["pin", "frame", "illustration", "trim"]) {
            expect(container.querySelector(`.cosmetic-${part}.cosmetic-${finish} path`)).not.toBeNull()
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

    it.each(["", "unknown", "frame.", "frame.unknown", "frame.solar", "nameplate.orbit", "frame.season-2x",
        "__proto__", "toString"])("leaves an unknown %j plain", design => {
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
            {legacyFrames.map(design => <ProfileArt key={design} design={design}>Bo</ProfileArt>)}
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
