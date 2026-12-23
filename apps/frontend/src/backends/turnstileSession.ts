import {Code, ConnectError, createPromiseClient, PromiseClient} from "@connectrpc/connect"
import {clientTransport} from "./clientTransport.ts"
import {AuthService} from "../gen/grpc/auth/v1/auth_connect.ts"
import {SessionProvider, SessionUnavailableError} from "./session.ts"
import {Config} from "@clickplanet/net/transport.ts"
import {Landing} from "../domain/landing.ts"

export function newAuthServiceClient(config: Config): PromiseClient<typeof AuthService> {
    return createPromiseClient(AuthService, clientTransport(config, "auth"))
}

export type Attester = () => Promise<string>

const REFRESH_MARGIN_MS = 60_000

// identity: from ResumeSession, which names the account and proves no Turnstile check. Absent, a click token.
export type HeldSession = {
    value: string
    expiresAt: number
    identity?: true
}

export type TokenStore = {
    read(): HeldSession | undefined
    write(session: HeldSession): void
    clear(): void
}

const NO_STORE: TokenStore = {
    read: () => undefined,
    write: () => {
    },
    clear: () => {
    },
}

export type SessionClientOptions = {
    refreshMarginMs?: number
    now?: () => number
    store?: TokenStore
    // Settles once the name in a player's address is read, or at once.
    landing?: Promise<Landing>
}

export class SessionClient implements SessionProvider {
    private current?: HeldSession
    private pending?: Promise<string>
    private resuming?: Promise<string | undefined>
    private generation = 0
    private readonly tokenListeners = new Set<(token: string) => void>()

    private readonly refreshMarginMs: number
    private readonly now: () => number
    private readonly store: TokenStore
    private readonly landing?: Promise<Landing>

    constructor(
        private readonly client: PromiseClient<typeof AuthService>,
        private readonly attest: Attester,
        options: SessionClientOptions = {},
    ) {
        this.refreshMarginMs = options.refreshMarginMs ?? REFRESH_MARGIN_MS
        this.now = options.now ?? (() => Date.now())
        this.store = options.store ?? NO_STORE
        this.landing = options.landing

        const kept = this.store.read()
        if (kept && this.now() < kept.expiresAt - this.refreshMarginMs) this.current = kept
    }

    public async token(): Promise<string> {
        return this.held() ?? this.mint()
    }

    // Never the identity token: what acts sends this, and the server refuses it one.
    public held(): string | undefined {
        const current = this.fresh()
        return current && !current.identity ? current.value : undefined
    }

    public async identity(): Promise<string | undefined> {
        return this.heldIdentity() ?? this.resume()
    }

    public heldIdentity(): string | undefined {
        return this.fresh()?.value
    }

    public async recoverIdentity(rejected: string): Promise<string | undefined> {
        // A late refusal cannot discard a newer token, interrupt a click mint or undo a sign-out.
        if (this.current?.value === rejected) {
            this.invalidate(rejected)
            await this.resume()
        } else if (this.resuming) {
            await this.resuming
        }
        return this.heldIdentity()
    }

    public listenForTokens(onToken: (token: string) => void): () => void {
        this.tokenListeners.add(onToken)
        return () => this.tokenListeners.delete(onToken)
    }

    public invalidate(rejected?: string): void {
        if (rejected !== undefined && this.current?.value !== rejected) return
        this.current = undefined
        this.store.clear()
        if (rejected === undefined) {
            this.pending = undefined
            this.resuming = undefined
            this.generation++
        }
    }

    private fresh(): HeldSession | undefined {
        const current = this.current
        return current && this.now() < current.expiresAt - this.refreshMarginMs ? current : undefined
    }

    private resume(): Promise<string | undefined> {
        if (this.resuming) return this.resuming

        const resuming = this.resumeSession(this.generation).finally(() => {
            if (this.resuming === resuming) this.resuming = undefined
        })
        this.resuming = resuming

        return resuming
    }

    private async resumeSession(generation: number): Promise<string | undefined> {
        try {
            const res = await this.client.resumeSession({})
            if (!res.token) return undefined

            // A click token minted meanwhile names the same account and proves more: it stays.
            if (generation === this.generation && !this.fresh()) {
                this.hold({value: res.token, expiresAt: Number(res.expiresAtUnixMs), identity: true})
            }

            return res.token
        } catch (e) {
            console.error("The session could not be resumed", e)
            return undefined
        }
    }

    private mint(): Promise<string> {
        if (this.pending) return this.pending

        const pending = this.createSession(this.generation).finally(() => {
            if (this.pending === pending) this.pending = undefined
        })
        this.pending = pending

        return pending
    }

    private async createSession(generation: number): Promise<string> {
        let verifiedInBrowser = false
        try {
            const attestationToken = await this.attest()
            verifiedInBrowser = true
            const res = await this.client.createSession({attestationToken, landing: await this.landing})

            if (generation === this.generation) {
                this.hold({value: res.token, expiresAt: Number(res.expiresAtUnixMs)})
            }

            return res.token
        } catch (e) {
            if (generation === this.generation) {
                this.current = undefined
                this.store.clear()
            }
            const code = e instanceof ConnectError ? e.code : undefined
            const reason = !verifiedInBrowser || code === Code.PermissionDenied ? "verification"
                : code === Code.ResourceExhausted ? "rate-limited" : "session"
            throw new SessionUnavailableError({cause: e, reason})
        }
    }

    // A listener that fails must not fail the mint or the resume that told it.
    private hold(session: HeldSession): void {
        this.current = session
        this.store.write(session)
        this.tokenListeners.forEach((listener) => {
            try {
                listener(session.value)
            } catch (e) {
                console.error("A listener of the session's tokens failed", e)
            }
        })
    }
}

export const SESSION_STORAGE_KEY = "clickplanet-session"

export function localTokenStore(): TokenStore {
    return {
        read(): HeldSession | undefined {
            try {
                const kept = window.localStorage.getItem(SESSION_STORAGE_KEY)
                if (!kept) return undefined

                const held = JSON.parse(kept) as Partial<HeldSession>
                if (typeof held.value !== "string" || typeof held.expiresAt !== "number") return undefined

                return held.identity === true
                    ? {value: held.value, expiresAt: held.expiresAt, identity: true}
                    : {value: held.value, expiresAt: held.expiresAt}
            } catch {
                return undefined
            }
        },
        write(session: HeldSession): void {
            try {
                window.localStorage.setItem(SESSION_STORAGE_KEY, JSON.stringify(session))
            } catch {
                // storage unavailable
            }
        },
        clear(): void {
            try {
                window.localStorage.removeItem(SESSION_STORAGE_KEY)
            } catch {
                // storage unavailable
            }
        },
    }
}

const SCRIPT_URL = "https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit"

const ATTESTATION_TIMEOUT_MS = 30_000

// A person who has to find and tick the box needs more than the 30 s an invisible check gets.
const ASKING_TIMEOUT_MS = 5 * 60_000

type TurnstileOptions = {
    sitekey: string
    action: string
    appearance: "always" | "execute" | "interaction-only"
    callback: (token: string) => void
    "error-callback": (code?: string) => void
    "timeout-callback": () => void
    "before-interactive-callback": () => void
    "after-interactive-callback": () => void
}

type TurnstileApi = {
    render(container: HTMLElement, options: TurnstileOptions): string | undefined
    remove(widgetId: string): void
}

declare global {
    interface Window {
        turnstile?: TurnstileApi
    }
}

let scriptPromise: Promise<TurnstileApi> | undefined

function loadTurnstile(): Promise<TurnstileApi> {
    if (scriptPromise) return scriptPromise

    scriptPromise = new Promise<TurnstileApi>((resolve, reject) => {
        if (window.turnstile) {
            resolve(window.turnstile)
            return
        }

        const script = document.createElement("script")
        script.src = SCRIPT_URL
        script.async = true
        script.defer = true

        script.onload = () => {
            if (!window.turnstile) {
                reject(new Error("the Turnstile script loaded without defining its API"))
                return
            }
            resolve(window.turnstile)
        }

        script.onerror = () => reject(new Error("failed to load the Turnstile script"))

        document.head.appendChild(script)
    }).catch((e) => {
        scriptPromise = undefined
        throw e
    })

    return scriptPromise
}

let host: HTMLElement | undefined

function turnstileHost(): HTMLElement {
    if (host?.isConnected) return host

    host = document.createElement("div")
    host.className = "turnstile-host"
    document.body.appendChild(host)

    return host
}

let askingWidgets = 0

function countAsking(change: 1 | -1): void {
    askingWidgets += change
    turnstileHost().classList.toggle("asking", askingWidgets > 0)
}

export function turnstileAttester(sitekey: string, action: string): Attester {
    return () => new Promise<string>((resolve, reject) => {
        loadTurnstile().then((turnstile) => {
            let widgetId: string | undefined
            let settled = false
            let asking = false

            const discard = () => {
                if (widgetId === undefined) return
                turnstile.remove(widgetId)
                widgetId = undefined
            }

            const stopAsking = () => {
                if (!asking) return
                asking = false
                countAsking(-1)
            }

            const finish = (outcome: () => void) => {
                if (settled) return
                settled = true
                clearTimeout(timer)
                stopAsking()
                discard()
                outcome()
            }

            const expire = () => finish(() => reject(new Error("Turnstile did not answer in time")))

            let timer = setTimeout(expire, ATTESTATION_TIMEOUT_MS)

            widgetId = turnstile.render(turnstileHost(), {
                sitekey,
                action,
                appearance: "interaction-only",
                callback: (token) => finish(() => resolve(token)),
                "error-callback": (code) => finish(() => reject(new Error(`Turnstile failed: ${code ?? "unknown"}`))),
                "timeout-callback": () => finish(() => reject(new Error("the Turnstile challenge timed out"))),
                "before-interactive-callback": () => {
                    if (settled || asking) return
                    asking = true
                    countAsking(1)
                    clearTimeout(timer)
                    timer = setTimeout(expire, ASKING_TIMEOUT_MS)
                },
                "after-interactive-callback": stopAsking,
            })

            if (widgetId === undefined) {
                finish(() => reject(new Error("Turnstile refused to render a widget")))
                return
            }

            // Turnstile may call back inside render(), before widgetId was set.
            if (settled) discard()
        }).catch(reject)
    })
}
