import {EMAIL_KEY, EmailKeyBackend, KeyOutcome, MailClicksBackend, MarketingEmailsBackend} from "./emails.ts"

// One account's emails: the game's switch and the /emails page read and set the same yes or no. Every key of the key's
// shape is that account's, so /emails?k=<32 hex characters> works and anything else reads as unknown.
export class FakeEmailsBackend implements MarketingEmailsBackend, EmailKeyBackend, MailClicksBackend {
    private on = true
    // Each mail whose link opened, its first click kept.
    public readonly clicks = new Set<string>()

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

    public async clicked(mail: string): Promise<void> {
        this.clicks.add(mail)
    }

    private byKey(key: string, on: boolean): KeyOutcome {
        if (!EMAIL_KEY.test(key)) return "unknown"
        this.on = on
        return "done"
    }
}
