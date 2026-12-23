import {Code, ConnectError, type Interceptor} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import type {Config} from "@clickplanet/net/transport.ts"
import {SESSION_HEADER} from "./session.ts"

// Fetch pools connections by credentials mode. Using a different pool from auth can put the game on IPv4
// after the browser obtained its address-bound token over IPv6. Keep public, cacheable reads out of this pool.
const sessionConnection: Interceptor = next => req => {
    if (req.header.get(SESSION_HEADER)) req.init.credentials = "include"
    return next(req)
}

// Connect only turns methods marked side-effect-free into GETs. Some services always use POST.
// The auth, revalidation and page-exit requests each need their own fetch options.
export function clientTransport(
    {baseUrl, interceptors, timeoutMs = 5000}: Config,
    mode: "standard" | "post" | "auth" | "fresh" | "keepalive" = "standard",
) {
    const binary = {baseUrl, interceptors: [...(interceptors ?? []), sessionConnection], useBinaryFormat: true}
    const calls = {...binary, defaultTimeoutMs: timeoutMs}
    switch (mode) {
        case "standard":
            return createConnectTransport({...calls, useHttpGet: true})
        case "post":
            return createConnectTransport(calls)
        case "auth":
            return createConnectTransport({...calls, credentials: "include"})
        case "fresh":
            return createConnectTransport({...calls, useHttpGet: true, fetch: (url, init) => fetch(url, {...init, cache: "no-cache"})})
        case "keepalive":
            return createConnectTransport({...binary, fetch: (url, init) => fetch(url, {...init, keepalive: true})})
    }
}

// An optional service may be missing from the server or from the route in front of it.
export function absent(e: unknown): boolean {
    return e instanceof ConnectError && (e.code === Code.Unimplemented || e.code === Code.NotFound)
}
