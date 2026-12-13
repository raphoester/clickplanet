import {describe, expect, it} from "vitest"
import home from "../index.html?raw"
import privacy from "../privacy.html?raw"
import terms from "../terms.html?raw"
import sale from "../sale.html?raw"
import refunds from "../refunds.html?raw"
import {DISCORD_JOIN_PATH} from "./domain/discordJoin.ts"

describe("the Discord links", () => {
    for (const [page, html] of Object.entries({home, privacy, terms})) {
        it(`join from the ${page} page by the game's Discord sign-in, never by an invite`, () => {
            expect(html).toContain(`href="${DISCORD_JOIN_PATH}"`)
            expect(html).not.toContain("discord.gg")
            expect(html).not.toContain("discord.com/invite")
        })
    }
})

describe("the social profiles", () => {
    for (const [name, domain] of Object.entries({TIKTOK_PROFILE: "tiktok.com", YOUTUBE_CHANNEL: "youtube.com", INSTAGRAM_PROFILE: "instagram.com"})) {
        it(`${name} reaches the home page from links.ts, never written there by hand`, () => {
            expect(home).toContain(`href="%${name}%"`)
            for (const html of [home, privacy, terms, sale, refunds]) expect(html).not.toContain(domain)
        })
    }
})

describe("the terms of sale and the refunds", () => {
    for (const [page, html] of Object.entries({home, privacy, terms})) {
        it(`are linked from the ${page} page`, () => {
            expect(html).toContain(`href="/sale"`)
            expect(html).toContain(`href="/refunds"`)
        })
    }

    for (const [page, html] of Object.entries({sale, refunds})) {
        it(`name the ${page} page as its own canonical address`, () => {
            expect(html).toContain(`<link rel="canonical" href="https://clickplanet.lol/${page}"/>`)
        })
    }
})

describe("store disclosures", () => {
    const pages = {sale, refunds, terms, privacy}
    for (const [page, html] of Object.entries(pages)) {
        it(`keeps ${page} accurate for paid items and links to real sections`, () => {
            expect(html.match(/<h2 id="cosmetics">/g)).toHaveLength(1)
            expect(html.match(/<h2 id="shekels">/g)).toHaveLength(1)
            expect(html).not.toMatch(/testing only|cosmetic checkout is a test|No real money is charged|test collection/i)
            for (const [, target, anchor] of html.matchAll(/href="(?:\/(sale|refunds|terms|privacy))?#([^"]+)"/g)) {
                const linked = target ? pages[target as keyof typeof pages] : html
                expect(linked, `${target || page}#${anchor}`).toContain(`id="${anchor}"`)
            }
        })
    }

    function section(html: string, id: "cosmetics" | "shekels") {
        return html.split(`<h2 id="${id}">`)[1].split(/<h2|<\/main>/)[0].replace(/\s+/g, " ")
    }

    it("explains one-time delivery, test mode and access after account deletion", () => {
        const cosmetics = section(sale, "cosmetics")
        expect(cosmetics).toContain("You pay once")
        expect(cosmetics).toContain("marked as a test")
        expect(cosmetics).toContain("as soon as payment is confirmed")
        expect(cosmetics).toContain("permanently deleted")
        expect(section(privacy, "cosmetics")).toContain("what you equip")
    })

    it("keeps the support address and distinguishes full and partial reversals", () => {
        const cosmetics = section(refunds, "cosmetics")
        expect(cosmetics).toContain("mailto:privacy@clickplanet.lol")
        expect(cosmetics).toContain("https://support.link.com/topics/sold-through-link")
        expect(cosmetics).toContain("full refund")
        expect(cosmetics).toContain("partial refund")
        expect(cosmetics).toContain("payment dispute")
    })

    it("keeps optional Shekel top-ups separate from direct checkout and item purchases", () => {
        const offer = section(sale, "shekels")
        expect(sale).toContain("Stripe Managed Payments")
        expect(offer).toContain("If the shop offers")
        expect(offer).toContain("Raphael Oester EOOD")
        expect(offer).toContain("standard Stripe Checkout")
        expect(offer).toContain("EUR")
        expect(offer).toContain("conversion fee")
        expect(offer).toContain("original euro price")
        expect(offer).toContain("confirm each purchase separately")
        expect(offer).toContain('href="/refunds#shekels"')
        expect(offer).toContain('href="/privacy#shekels"')
        expect(section(terms, "shekels")).toContain('href="/sale#shekels"')
    })

    it("directs Shekel refund requests to ClickPlanet and explains the balance adjustment", () => {
        const policy = section(refunds, "shekels")
        expect(policy).toContain("mailto:privacy@clickplanet.lol")
        expect(policy).not.toContain("link.com")
        expect(policy).toContain("unused Shekels")
        expect(policy).toContain("partial refund")
        expect(policy).toContain("round down")
        expect(policy).toContain("balance can go negative")
    })
})
