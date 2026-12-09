import {PushWords, WORDS_CACHE, WORDS_PATH} from "../../sw/alertText.ts"
import type {HeldPush, PushBrowser} from "./webPush.ts"

// The service worker's script, built by vite.config.ts's serviceWorker() at the root, so its scope is the whole site.
export const WORKER_PATH = "/sw.js"

// undefined where a push cannot work: no service worker, no PushManager or no Notification, as an iPhone's Safari
// outside the Home Screen.
export function browserPushOf(window: Window): PushBrowser | undefined {
    const {navigator} = window
    if (!("serviceWorker" in navigator) || !("PushManager" in window) || !("Notification" in window)) return undefined
    let registering: Promise<ServiceWorkerRegistration> | undefined
    const registration = () => {
        registering ??= navigator.serviceWorker.register(WORKER_PATH).then(() => navigator.serviceWorker.ready)
        return registering
    }

    return {
        permission: () => Notification.permission,
        requestPermission: () => Notification.requestPermission(),
        subscription: async () => {
            const held = await (await registration()).pushManager.getSubscription()
            return held ? heldOf(held) : undefined
        },
        subscribe: async (key) => heldOf(await (await registration()).pushManager.subscribe({
            userVisibleOnly: true,
            applicationServerKey: key as BufferSource,
        })),
        tellWorker: async (words: PushWords) => {
            const cache = await window.caches.open(WORDS_CACHE)
            await cache.put(WORDS_PATH, new Response(JSON.stringify(words), {headers: {"Content-Type": "application/json"}}))
        },
    }
}

function heldOf(subscription: PushSubscription): HeldPush {
    const {keys} = subscription.toJSON()
    const key = subscription.options.applicationServerKey
    return {
        endpoint: subscription.endpoint,
        key: key ? new Uint8Array(key) : undefined,
        json: {endpoint: subscription.endpoint, p256dh: keys?.p256dh ?? "", auth: keys?.auth ?? ""},
        unsubscribe: () => subscription.unsubscribe(),
    }
}
