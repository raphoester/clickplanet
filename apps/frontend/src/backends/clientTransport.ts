import {Code, ConnectError} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import type {Config} from "@clickplanet/net/transport.ts"

// Connect only turns methods marked side-effect-free into GETs. Some services always use POST.
// The auth, revalidation and page-exit requests each need their own fetch options.
export function clientTransport(
    {baseUrl, interceptors, timeoutMs = 5000}: Config,
    mode: "standard" | "post" | "auth" | "fresh" | "keepalive" = "standard",
) {
    const binary = {baseUrl, interceptors, useBinaryFormat: true}
    const calls = {...binary, defaultTimeoutMs: timeoutMs}
    switch (mode) {
        case "standard":
            return createConnectTransport({...calls, useHttpGet: true})
        case "post":
            return createConnectTransport(calls)
        case "auth":
            return createConnectTransport({...calls, fetch: (url, init) => fetch(url, {...init, credentials: "include"})})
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
