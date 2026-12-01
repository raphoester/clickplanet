import {Intent, OAuthProvider} from "../../backends/account.ts"

const PROVIDER_KEY = "clickplanet-sign-in-provider"
const INTENT_KEY = "clickplanet-sign-in-intent"
// "off" when the marketing box was unticked; absent when it was ticked, or showed nowhere.
const EMAILS_KEY = "clickplanet-sign-in-emails"

const OAUTH_PROVIDERS: readonly OAuthProvider[] = ["google", "discord"]

// emails: whether the box at sign-in was left ticked. The tab's session storage keeps it across the provider's
// redirect, so the callback can say no once the sign-in lands.
export type RememberedSignIn = {provider: OAuthProvider, intent: Intent, emails: boolean}

export function rememberSignIn(provider: OAuthProvider, intent: Intent, emails: boolean) {
    try {
        sessionStorage.setItem(PROVIDER_KEY, provider)
        sessionStorage.setItem(INTENT_KEY, intent)
        if (emails) sessionStorage.removeItem(EMAILS_KEY)
        else sessionStorage.setItem(EMAILS_KEY, "off")
    } catch {
        // storage unavailable
    }
}

export function rememberedSignIn(): RememberedSignIn | undefined {
    try {
        const provider = OAUTH_PROVIDERS.find((p) => p === sessionStorage.getItem(PROVIDER_KEY))
        if (!provider) return undefined
        return {
            provider,
            intent: sessionStorage.getItem(INTENT_KEY) === "link" ? "link" : "signIn",
            emails: sessionStorage.getItem(EMAILS_KEY) !== "off",
        }
    } catch {
        return undefined
    }
}
