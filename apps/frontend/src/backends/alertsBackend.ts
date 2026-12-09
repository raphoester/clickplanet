import {Code, ConnectError, createPromiseClient, PromiseClient} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import {AlertsService} from "../gen/grpc/alerts/v1/alerts_connect.ts"
import {PushDevice} from "../gen/grpc/alerts/v1/alerts_pb.ts"
import {AlertsBackend, DiscordLink, NOT_OFFERED} from "./alerts.ts"
import {BrowserPush, NO_PUSH, PushBackend, PushOffer} from "./push.ts"
import type {Device} from "./pushAsks.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"
import {Config, retrying} from "@clickplanet/net/transport.ts"

export function newAlertsServiceClient(config: Config): PromiseClient<typeof AlertsService> {
    return createPromiseClient(AlertsService, createConnectTransport({
        baseUrl: config.baseUrl,
        interceptors: config.interceptors,
        useBinaryFormat: true,
        useHttpGet: true,
        defaultTimeoutMs: config.timeoutMs ?? 5000,
    }))
}

const TO_WIRE: Record<Device, PushDevice> = {
    android: PushDevice.ANDROID,
    iphone: PushDevice.IPHONE,
    desktop: PushDevice.DESKTOP,
    other: PushDevice.OTHER,
}

export class ConnectAlertsBackend implements AlertsBackend, PushBackend {
    constructor(
        private readonly client: PromiseClient<typeof AlertsService>,
        private readonly session: SessionProvider,
    ) {
    }

    public async discordLink(): Promise<DiscordLink> {
        try {
            const res = await this.authenticated((headers) =>
                retrying(() => this.client.getDiscordLink({}, {headers}), "GetDiscordLink"))
            return {offered: res.offered, linked: res.linked, serverUrl: res.serverUrl}
        } catch (e) {
            if (e instanceof ConnectError && (e.code === Code.Unimplemented || e.code === Code.NotFound)) return NOT_OFFERED
            throw e
        }
    }

    public async offer(): Promise<PushOffer> {
        try {
            const res = await this.authenticated((headers) =>
                retrying(() => this.client.getPushOffer({}, {headers}), "GetPushOffer"))
            return res.offered ? {offered: true, key: res.vapidPublicKey} : NO_PUSH
        } catch (e) {
            if (e instanceof ConnectError && (e.code === Code.Unimplemented || e.code === Code.NotFound)) return NO_PUSH
            throw e
        }
    }

    public async subscribe(browser: BrowserPush, device: Device, language: string): Promise<void> {
        await this.authenticated((headers) => this.client.subscribePush({...browser, device: TO_WIRE[device], language}, {headers}))
    }

    public async unsubscribe(endpoint: string): Promise<void> {
        await this.authenticated((headers) => this.client.unsubscribePush({endpoint}, {headers}))
    }

    public async open(send: string): Promise<void> {
        await this.authenticated((headers) => this.client.openPushAlert({sendId: send}, {headers}))
    }

    private async authenticated<T>(call: (headers: Headers) => Promise<T>): Promise<T> {
        try {
            return await call(await this.headers())
        } catch (e) {
            if (!(e instanceof ConnectError) || e.code !== Code.Unauthenticated) throw e

            this.session.invalidate()
            return await call(await this.headers())
        }
    }

    private async headers(): Promise<Headers> {
        const token = await this.session.token()

        const headers = new Headers()
        if (token) headers.set(SESSION_HEADER, token)
        return headers
    }
}
