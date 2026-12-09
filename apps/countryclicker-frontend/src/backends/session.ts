import {Interceptor} from "@connectrpc/connect"

// ClickPlanet's header: every call names its guest by the token the page keeps, never a cookie, so both domains reach
// one API host.
export const SESSION_HEADER = "X-Session-Token"

export const GUEST_STORAGE_KEY = "countryclicker-guest"

export type TokenStore = {
    read(): string | undefined
    write(token: string): void
}

export function localTokenStore(): TokenStore {
    let held: string | undefined
    return {
        read() {
            try {
                return window.localStorage.getItem(GUEST_STORAGE_KEY) ?? held
            } catch {
                return held
            }
        },
        write(token) {
            held = token
            try {
                window.localStorage.setItem(GUEST_STORAGE_KEY, token)
            } catch {
                // storage unavailable: the guest lasts as long as the page
            }
        },
    }
}

export function sessionInterceptor(tokens: TokenStore): Interceptor {
    return (next) => async (req) => {
        const token = tokens.read()
        // Set again on a call sent a second time: the guest may be a new one by then.
        if (token) req.header.set(SESSION_HEADER, token)
        return next(req)
    }
}
