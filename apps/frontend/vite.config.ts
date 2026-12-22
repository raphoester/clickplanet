import {fileURLToPath} from 'node:url'
import {searchForWorkspaceRoot} from 'vite'
import {build} from 'esbuild'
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
        transformIndexHtml: {
            order: "pre",
            handler: (html, context) => context.server && process.env.VITE_LOCAL_WORLD === "1" ? withoutAnalytics(html) : html,
        },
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

// The service worker at /sw.js, whose scope is the whole site: one classic script, src/sw/sw.ts bundled whole, since a
// worker cannot import the page's chunks. npm run dev serves it fresh at each request, with the fake's message handler
// (docs/web-push.md).
function serviceWorker(): Plugin {
    const PATH = "/sw.js"
    const entry = fileURLToPath(new URL("./src/sw/sw.ts", import.meta.url))
    const bundled = async (dev: boolean) => {
        const out = await build({
            entryPoints: [entry], bundle: true, write: false, format: "iife", target: "es2020", minify: !dev,
            define: {FAKE_PUSH: String(dev)}, logLevel: "silent",
        })
        return out.outputFiles[0].text
    }

    return {
        name: "clickplanet-service-worker",
        configureServer(server) {
            server.middlewares.use((req, res, next) => {
                if (new URL(req.url ?? "/", "http://localhost").pathname !== PATH) return next()
                bundled(true).then((script) => {
                    res.setHeader("Content-Type", "text/javascript")
                    res.setHeader("Cache-Control", "no-cache")
                    res.end(script)
                }, next)
            })
        },
        async generateBundle() {
            this.emitFile({type: "asset", fileName: PATH.slice(1), source: await bundled(false)})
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
    plugins: [react(), glsl(), gameRoutes(), pageRoutes(), flagAddresses(), serviceWorker()],
    base: "/",
    resolve: {
        dedupe: ["three", "react", "react-dom", "@connectrpc/connect", "@bufbuild/protobuf"],
        alias: [
            {find: "@flag-atlas/atlas.json", replacement: fileURLToPath(new URL("./static/countries/atlas.json", import.meta.url))},
            {find: "@flag-atlas/flagFit.json", replacement: fileURLToPath(new URL("./static/countries/flagFit.json", import.meta.url))},
            {find: "@flag-atlas/flagPalette.json", replacement: fileURLToPath(new URL("./static/countries/flagPalette.json", import.meta.url))},
            {find: "@flag-atlas/atlasAsset.ts", replacement: fileURLToPath(new URL("./src/app/viewer/atlasAsset.ts", import.meta.url))},
        ],
    },
    server: {
        fs: {allow: [searchForWorkspaceRoot(process.cwd()), "../../packages"]},
    },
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
        include: ["src/**/*.test.ts", "src/**/*.test.tsx", "void/**/*.test.ts", "scripts/**/*.test.mjs", "node_modules/@clickplanet/*/src/**/*.test.ts", "node_modules/@clickplanet/*/src/**/*.test.tsx"],
        exclude: ["**/node_modules/!(@clickplanet)/**", "**/node_modules/@clickplanet/*/node_modules/**"],
        environment: "node",
    },
})
