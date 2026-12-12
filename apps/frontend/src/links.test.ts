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

describe("cosmetic collection disclosures", () => {
    const pages = {sale, refunds, terms, privacy}
    for (const [page, html] of Object.entries(pages)) {
        it(`keeps ${page} accurate for paid items and links to real sections`, () => {
            expect(html.match(/<h2 id="cosmetics">/g)).toHaveLength(1)
            expect(html).not.toMatch(/testing only|cosmetic checkout is a test|No real money is charged|test collection/i)
            for (const [, target, anchor] of html.matchAll(/href="(?:\/(sale|refunds|terms|privacy))?#([^"]+)"/g)) {
                const linked = target ? pages[target as keyof typeof pages] : html
                expect(linked, `${target || page}#${anchor}`).toContain(`id="${anchor}"`)
            }
        })
    }

    it("explains one-time delivery, test mode and access after account deletion", () => {
        const cosmetics = sale.split('<h2 id="cosmetics">')[1]
        expect(cosmetics).toContain("You pay once")
        expect(cosmetics).toContain("marked as a test")
        expect(cosmetics).toContain("as soon as payment is confirmed")
        expect(cosmetics).toContain("permanently deleted")
        expect(privacy.split('<h2 id="cosmetics">')[1]).toContain("what you equip")
    })

    it("keeps the support address and distinguishes full and partial reversals", () => {
        const cosmetics = refunds.split('<h2 id="cosmetics">')[1]
        expect(cosmetics).toContain("mailto:privacy@clickplanet.lol")
        expect(cosmetics).toContain("https://support.link.com/topics/sold-through-link")
        expect(cosmetics).toContain("full refund")
        expect(cosmetics).toContain("partial refund")
        expect(cosmetics).toContain("payment dispute")
    })
})
