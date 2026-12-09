import {Code, ConnectError, type Interceptor} from "@connectrpc/connect"

// A session the server no longer knows, met in the middle of a page's life: the page renews it once and sends the call
// once more, as ClickPlanet's click does (planetBackend's clickTile). Calls refused together share one renewal. A
// stream is left alone: it stops or reopens by its own rules (openStream).
export function renewalInterceptor(renew: () => Promise<void>): Interceptor {
    let renewing: Promise<void> | undefined

    return (next) => async (req) => {
        try {
            return await next(req)
        } catch (e) {
            if (req.stream || !(e instanceof ConnectError) || e.code !== Code.Unauthenticated) throw e

            renewing ??= renew().finally(() => {
                renewing = undefined
            })
            await renewing
            return next(req)
        }
    }
}
