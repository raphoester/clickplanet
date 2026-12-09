import {Code, ConnectError, createPromiseClient, PromiseClient} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import {EmailService} from "../gen/grpc/promo/v1/emails_connect.ts"
import {EmailKeyBackend, KeyOutcome, MailClicksBackend, MarketingEmailsBackend} from "./emails.ts"
import {SESSION_HEADER, SessionProvider} from "./session.ts"
import {Config, retrying} from "@clickplanet/net/transport.ts"

export function newEmailServiceClient(config: Config): PromiseClient<typeof EmailService> {
    return createPromiseClient(EmailService, createConnectTransport({
        baseUrl: config.baseUrl,
        interceptors: config.interceptors,
        useBinaryFormat: true,
        useHttpGet: true,
        defaultTimeoutMs: config.timeoutMs ?? 5000,
    }))
}

// A set says what is kept, whatever was before: sent twice, it is the same.
export class ConnectEmailsBackend implements MarketingEmailsBackend {
    constructor(
        private readonly client: PromiseClient<typeof EmailService>,
        private readonly session: SessionProvider,
    ) {
    }

    public async emailsOn(): Promise<boolean> {
        const headers = await this.identified()
        const res = await retrying(() => this.client.getEmails({}, {headers}), "GetEmails")
        return res.on
    }

    public async setEmailsOn(on: boolean): Promise<boolean> {
        const headers = await this.identified()
        const res = await retrying(() => this.client.setEmails({on}, {headers}), "SetEmails")
        return res.on
    }

    private async identified(): Promise<Headers> {
        const token = await this.session.identity()
        if (!token) throw new Error("no identity token to answer for")
        return new Headers({[SESSION_HEADER]: token})
    }
}

export class ConnectEmailKeyBackend implements EmailKeyBackend, MailClicksBackend {
    constructor(private readonly client: PromiseClient<typeof EmailService>) {
    }

    public stop(key: string): Promise<KeyOutcome> {
        return outcomeOf(() => this.client.stopEmails({key}), "StopEmails")
    }

    public resume(key: string): Promise<KeyOutcome> {
        return outcomeOf(() => this.client.resumeEmails({key}), "ResumeEmails")
    }

    // Twice is once: a call missed is sent again.
    public async clicked(mail: string): Promise<void> {
        await retrying(() => this.client.mailClicked({mailId: mail}), "MailClicked")
    }
}

async function outcomeOf(call: () => Promise<unknown>, what: string): Promise<KeyOutcome> {
    try {
        await retrying(call, what)
        return "done"
    } catch (e) {
        if (e instanceof ConnectError && [Code.NotFound, Code.InvalidArgument].includes(e.code)) return "unknown"
        throw e
    }
}
