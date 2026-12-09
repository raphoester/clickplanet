import {fileURLToPath} from 'node:url'
import {searchForWorkspaceRoot} from 'vite'
import {defineConfig} from 'vitest/config'
import react from '@vitejs/plugin-react'
import glsl from 'vite-plugin-glsl'

export default defineConfig({
    plugins: [react(), glsl()],
    base: "/",
    resolve: {
        dedupe: ["three", "react", "react-dom", "@connectrpc/connect", "@bufbuild/protobuf"],
        alias: [
            {find: "@flag-atlas/atlas.json", replacement: fileURLToPath(new URL("./static/countries/atlas.json", import.meta.url))},
            {find: "@flag-atlas/flagFit.json", replacement: fileURLToPath(new URL("./static/countries/flagFit.json", import.meta.url))},
            {find: "@flag-atlas/atlasAsset.ts", replacement: fileURLToPath(new URL("./src/app/viewer/atlasAsset.ts", import.meta.url))},
        ],
    },
    server: {
        fs: {allow: [searchForWorkspaceRoot(process.cwd()), "../../packages"]},
    },
    test: {
        include: ["src/**/*.test.ts", "src/**/*.test.tsx", "scripts/**/*.test.mjs", "node_modules/@clickplanet/*/src/**/*.test.ts", "node_modules/@clickplanet/*/src/**/*.test.tsx"],
        exclude: ["**/node_modules/!(@clickplanet)/**", "**/node_modules/@clickplanet/*/node_modules/**"],
        environment: "node",
    },
})
