import {EMAIL_KEY, EmailKeyBackend, KeyOutcome, MarketingEmailsBackend} from "./emails.ts"

// One account's emails: the game's switch and the /emails page read and set the same yes or no. Every key of the key's
// shape is that account's, so /emails?k=<32 hex characters> works and anything else reads as unknown.
export class FakeEmailsBackend implements MarketingEmailsBackend, EmailKeyBackend {
    private on = true

    public async emailsOn(): Promise<boolean> {
        return this.on
    }

    public async setEmailsOn(on: boolean): Promise<boolean> {
        this.on = on
        return on
    }

    public async stop(key: string): Promise<KeyOutcome> {
        return this.byKey(key, false)
    }

    public async resume(key: string): Promise<KeyOutcome> {
        return this.byKey(key, true)
    }

    private byKey(key: string, on: boolean): KeyOutcome {
        if (!EMAIL_KEY.test(key)) return "unknown"
        this.on = on
        return "done"
    }
}
