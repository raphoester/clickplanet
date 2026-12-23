import {Code, ConnectError} from "@connectrpc/connect"

export interface SessionProvider {
    token(): Promise<string | undefined>

    held(): string | undefined

    identity(): Promise<string | undefined>

    heldIdentity(): string | undefined

    // A read was refused after a network change. Resume from the cookie without starting a browser check.
    recoverIdentity?(rejected: string): Promise<string | undefined>

    // A refusal retires only that token. An account change invalidates everything in flight as well.
    invalidate(rejected?: string): void

    // Each token it starts holding, minted or resumed. A provider whose token never changes has none to tell.
    listenForTokens?(onToken: (token: string) => void): () => void
}

export const SESSION_HEADER = "X-Session-Token"

// Retry only an explicit session refusal. A lost response could already have spent the click or sent the message.
export async function withClickSession<T>(
    session: SessionProvider,
    call: (headers: Headers, token: string | undefined) => Promise<T>,
    unavailable: (cause: unknown) => unknown = cause => cause,
): Promise<T> {
    const obtain = () => session.token().catch(e => { throw unavailable(e) })
    const send = (value: string | undefined) => call(new Headers(value ? {[SESSION_HEADER]: value} : undefined), value)
    const token = await obtain()
    try {
        return await send(token)
    } catch (e) {
        if (!(e instanceof ConnectError) || e.code !== Code.Unauthenticated) throw e
        if (token) session.invalidate(token)
        return send(await obtain())
    }
}

export type SessionFailureReason = "verification" | "session" | "rate-limited"

export class SessionUnavailableError extends Error {
    readonly reason: SessionFailureReason

    constructor(options?: {cause?: unknown, reason?: SessionFailureReason}) {
        super("could not start a session", options)
        this.name = "SessionUnavailableError"
        this.reason = options?.reason ?? "session"
    }
}

export class NoSession implements SessionProvider {
    public async token(): Promise<string | undefined> {
        return undefined
    }

    public held(): string | undefined {
        return undefined
    }

    public async identity(): Promise<string | undefined> {
        return undefined
    }

    public heldIdentity(): string | undefined {
        return undefined
    }

    public invalidate(): void {
    }
}
