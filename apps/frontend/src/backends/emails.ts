// A signed-in player's yes or no to the marketing emails, which the promo module keeps, not the account: true until it
// says no.
export interface MarketingEmailsBackend {
    emailsOn(): Promise<boolean>

    setEmailsOn(on: boolean): Promise<boolean>
}

// The key of a mail's Unsubscribe link, clickplanet.lol/emails?k=<key>: 32 lowercase hexadecimal characters.
export const EMAIL_KEY = /^[0-9a-f]{32}$/

// "unknown": a key no account holds, or none at all. The page says so in one line.
export type KeyOutcome = "done" | "unknown"

// The page a mail's Unsubscribe link opens. No token: the key is the proof.
export interface EmailKeyBackend {
    stop(key: string): Promise<KeyOutcome>

    resume(key: string): Promise<KeyOutcome>
}

// A marketing mail's link opened: promo keeps its first click. No token: a mail's links name no account.
export interface MailClicksBackend {
    clicked(mail: string): Promise<void>
}
