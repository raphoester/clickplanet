import {createPromiseClient} from "@connectrpc/connect"
import {JourneyService} from "../gen/grpc/shop/v1/journey_connect.ts"
import {WalletPaymentMethod as Method} from "../gen/grpc/shop/v1/wallet_pb.ts"
import type {WalletPaymentMethod} from "../domain/wallet.ts"
import {clientTransport} from "./clientTransport.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"

export type ShopReport = {
    journeyId: string
    eventId: string
    event: string
    device: string
    source: "mail" | "unknown"
    entry?: string
    product?: string
    promo?: boolean
    experiment?: string
    method?: WalletPaymentMethod
}

const METHODS: Record<WalletPaymentMethod, Method> = {
    card: Method.CARD, paysafecard: Method.PAYSAFECARD, phoneCredit: Method.PHONE_CREDIT, epin: Method.EPIN,
}

type Session = Pick<SessionProvider, "heldIdentity" | "listenForTokens">

// A sign-in invalidates the old token. The returning page can render before its own resume finishes.
function returningToken(session: Session): Promise<string | undefined> {
    return new Promise(resolve => {
        const finish = (token?: string) => {
            clearTimeout(timer)
            stop?.()
            resolve(token)
        }
        const timer = setTimeout(finish, 5000)
        const stop = session.listenForTokens?.(finish)
    })
}

// No health/restart interceptors, retry queue, token refresh or mint. Even a failed redirect report is disposable.
export function shopReporter(baseUrl: string, session: Session) {
    const client = createPromiseClient(JourneyService, clientTransport({baseUrl}, "keepalive"))
    let sending = 0
    return async (report: ShopReport) => {
        if (sending >= 16) return
        sending++
        try {
            let token = session.heldIdentity()
            if (!token && session.listenForTokens && (report.event === "auth_return" || report.event === "cancel")) {
                token = await returningToken(session)
            }
            const {method, ...rest} = report
            if (token) await client.recordJourney({...rest, method: method && METHODS[method]}, {headers: {[SESSION_HEADER]: token}, timeoutMs: 2000})
        } finally {
            sending--
        }
    }
}
