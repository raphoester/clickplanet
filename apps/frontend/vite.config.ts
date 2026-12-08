import {defineConfig, Plugin} from 'vitest/config'
import react from '@vitejs/plugin-react'
import glsl from 'vite-plugin-glsl'
import {INSTAGRAM_PROFILE, TIKTOK_PROFILE, YOUTUBE_CHANNEL} from './src/links.ts'
import {WEB_ANALYTICS_TOKEN, withoutAnalytics} from './src/webAnalytics.ts'
import {withFlagCodes} from './src/flagCodes.ts'

// The archive's, the video's and the emails' pages at their paths in npm run dev, as the Workers asset handler serves
// archive.html at /archive.
function pageRoutes(): Plugin {
    const PAGES = new Map([["/archive", "archive.html"], ["/video", "video.html"], ["/emails", "emails.html"]])

    return {
        name: "clickplanet-page-routes",
        configureServer(server) {
            server.middlewares.use((req, _res, next) => {
                const url = new URL(req.url ?? "/", "http://localhost")
                const page = PAGES.get(url.pathname.replace(/\/+$/, ""))
                if (page) req.url = `/${page}${url.search}`
                next()
            })
        },
    }
}

function gameRoutes(): Plugin {
    const GAME = "play.html"
    const CALLBACK = "auth/callback.html"
    const ROUTES = ["/play", "/auth/callback"]

    return {
        name: "clickplanet-game-routes",
        enforce: "post",
        configureServer(server) {
            server.middlewares.use((req, _res, next) => {
                const url = new URL(req.url ?? "/", "http://localhost")
                if (ROUTES.includes(url.pathname.replace(/\/+$/, ""))) req.url = `/${GAME}${url.search}`
                next()
            })
        },
        generateBundle(_options, bundle) {
            const game = bundle[GAME]
            if (game?.type !== "asset" || typeof game.source !== "string") this.error(`${GAME} is missing from the bundle`)
            const callback = withoutAnalytics(game.source)
            if (callback.includes("cloudflareinsights")) this.error(`${CALLBACK} still loads the analytics beacon`)
            this.emitFile({type: "asset", fileName: CALLBACK, source: callback})
        },
    }
}

function flagAddresses(): Plugin {
    return {
        name: "clickplanet-flag-addresses",
        transformIndexHtml: (html) => withFlagCodes(html),
    }
}

export default defineConfig({
    plugins: [react(), glsl(), gameRoutes(), pageRoutes(), flagAddresses()],
    base: "/",
    define: {
        "import.meta.env.TIKTOK_PROFILE": JSON.stringify(TIKTOK_PROFILE),
        "import.meta.env.YOUTUBE_CHANNEL": JSON.stringify(YOUTUBE_CHANNEL),
        "import.meta.env.INSTAGRAM_PROFILE": JSON.stringify(INSTAGRAM_PROFILE),
        "import.meta.env.WEB_ANALYTICS_TOKEN": JSON.stringify(WEB_ANALYTICS_TOKEN),
    },
    build: {
        rollupOptions: {
            input: {home: "index.html", play: "play.html", archive: "archive.html", video: "video.html", privacy: "privacy.html", terms: "terms.html", sale: "sale.html", refunds: "refunds.html", emails: "emails.html"},
        },
    },
    test: {
        include: ["src/**/*.test.ts", "src/**/*.test.tsx", "scripts/**/*.test.mjs"],
        environment: "node",
    },
})
