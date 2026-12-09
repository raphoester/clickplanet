// The game's service worker, served at /sw.js (vite.config.ts's serviceWorker()): it shows an attack alert a push
// brings, in the page's language, and a tap opens the game at the attack. It caches nothing and serves no request.
import en from "../i18n/locales/en.json"
import {alertPath, AttackAlert, attackAlertOf} from "../domain/pushAlert.ts"
import {alertText, PushWords, WORDS_CACHE, WORDS_PATH} from "./alertText.ts"

// The DOM's types know no worker: the few parts used here.
type ExtendableEvent = Event & {waitUntil(promise: Promise<unknown>): void}
type PushEvent = ExtendableEvent & {data: {json(): unknown} | null}
type Shown = {data: unknown, close(): void}
type NotificationEvent = ExtendableEvent & {notification: Shown}
type WindowClient = {url: string, focus(): Promise<WindowClient>, navigate(url: string): Promise<WindowClient | null>}
type MessageEvent = ExtendableEvent & {data: unknown}
type Worker = {
    addEventListener(type: "install" | "activate", listener: (event: ExtendableEvent) => void): void
    addEventListener(type: "push", listener: (event: PushEvent) => void): void
    addEventListener(type: "notificationclick", listener: (event: NotificationEvent) => void): void
    addEventListener(type: "message", listener: (event: MessageEvent) => void): void
    skipWaiting(): Promise<void>
    registration: {showNotification(title: string, options: NotificationOptions & {renotify?: boolean}): Promise<void>}
    clients: {
        claim(): Promise<void>
        matchAll(options: {type: "window", includeUncontrolled: boolean}): Promise<WindowClient[]>
        openWindow(url: string): Promise<WindowClient | null>
    }
    location: {origin: string}
}

declare const self: Worker
// True in npm run dev alone: the fake's pushAttack() shows an alert through this worker with no push service.
declare const FAKE_PUSH: boolean

const ICON = "/static/favicon.png"
const GAME_PATH = "/play"

// The page's words were never written, or the browser cleared them: English, with each flag's code as its name.
const ENGLISH_WORDS: PushWords = {
    locale: "en",
    title: en["alerts.underAttack"],
    body: en["alerts.pushAlert.body"],
    bodyNowhere: en["alerts.pushAlert.bodyNowhere"],
    flags: {},
}

async function wordsOf(): Promise<PushWords> {
    try {
        const kept = await (await caches.open(WORDS_CACHE)).match(WORDS_PATH)
        return kept ? await kept.json() as PushWords : ENGLISH_WORDS
    } catch {
        return ENGLISH_WORDS
    }
}

async function show(alert: AttackAlert): Promise<void> {
    const {title, body} = alertText(alert, await wordsOf())
    await self.registration.showNotification(title, {
        body,
        icon: ICON,
        // One alert per flag on screen: a newer attack replaces the older, and rings again.
        tag: `attack-${alert.victim}`,
        renotify: true,
        data: {path: alertPath(alert)},
    })
}

self.addEventListener("install", () => void self.skipWaiting())
self.addEventListener("activate", (event) => event.waitUntil(self.clients.claim()))

self.addEventListener("push", (event) => {
    let payload: unknown
    try {
        payload = event.data?.json()
    } catch {
        return
    }
    const alert = attackAlertOf(payload)
    if (alert) event.waitUntil(show(alert))
})

// A game tab open is focused and moved to the attack, which loads it there, as a new tab would.
self.addEventListener("notificationclick", (event) => {
    event.notification.close()
    const data = event.notification.data as {path?: unknown} | null
    const path = typeof data?.path === "string" ? data.path : GAME_PATH
    event.waitUntil((async () => {
        const windows = await self.clients.matchAll({type: "window", includeUncontrolled: true})
        const game = windows.find((open) => new URL(open.url).pathname.startsWith(GAME_PATH))
        if (game) {
            try {
                const moved = await (await game.focus()).navigate(new URL(path, self.location.origin).href)
                if (moved) return
            } catch {
                // Not this worker's yet: a new tab instead.
            }
        }
        await self.clients.openWindow(path)
    })())
})

if (FAKE_PUSH) {
    self.addEventListener("message", (event) => {
        const alert = attackAlertOf(event.data)
        if (alert) event.waitUntil(show(alert))
    })
}
