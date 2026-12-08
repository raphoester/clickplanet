import {FormEvent, useId, useState} from "react"
import {CODE_LENGTH, Intent} from "../../backends/account.ts"
import {looksLikeAnAddress} from "../../domain/emailAddress.ts"
import {AccountState, AccountStore, PendingCode} from "./accountStore.ts"
import {t} from "../../i18n/page.ts"
import {rich} from "../../i18n/rich.tsx"
import "./Account.css"

type Ready = Extract<AccountState, {kind: "ready"}>

export type EmailSignInProps = {
    state: Ready
    store: AccountStore
    intent: Intent
    // The marketing box beside a sign-in, as it is when the code is sent. A link shows none.
    marketing?: boolean
}

export default function EmailSignIn({state, store, intent, marketing = true}: EmailSignInProps) {
    return state.code
        ? <CodeForm state={state} store={store} code={state.code} marketing={marketing}/>
        : <AddressForm state={state} store={store} intent={intent}/>
}

function AddressForm({state, store, intent}: EmailSignInProps) {
    const [address, setAddress] = useState("")
    const inputId = useId()
    const canSend = state.busy === undefined && looksLikeAnAddress(address)
    const besideButtons = state.offered.some((p) => p !== "email" && !state.me.linked.includes(p))
    const label = t(intent === "link" ? "signIn.linkEmail" : besideButtons ? "signIn.orWithEmail" : "signIn.withEmail")

    const submit = (event: FormEvent) => {
        event.preventDefault()
        if (canSend) void store.sendCode(address.trim(), intent)
    }

    return <form className="account-name account-email" onSubmit={submit} aria-busy={state.busy === "sendCode"}>
        <label className="menu-label" htmlFor={inputId}>{label}</label>
        <div className="account-name-row">
            <input id={inputId}
                   className="field account-name-input"
                   type="email"
                   inputMode="email"
                   autoComplete="email"
                   autoCapitalize="off"
                   spellCheck={false}
                   placeholder={t("signIn.emailPlaceholder")}
                   value={address}
                   onChange={(e) => setAddress(e.target.value)}/>
            <button type="submit" className="button button-mini button-action account-name-save" disabled={!canSend}>
                {t("signIn.sendCode")}
            </button>
        </div>
        <p className="account-name-hint">{t("signIn.noPassword")}</p>
    </form>
}

function CodeForm({state, store, code, marketing}: {state: Ready, store: AccountStore, code: PendingCode, marketing: boolean}) {
    const [draft, setDraft] = useState("")
    const inputId = useId()
    const digits = draft.replace(/\D/g, "")
    const busy = state.busy !== undefined
    const canCheck = !busy && digits.length === CODE_LENGTH

    const submit = (event: FormEvent) => {
        event.preventDefault()
        if (canCheck) void store.checkCode(digits, marketing)
    }

    return <form className="account-name account-email" onSubmit={submit} aria-busy={state.busy === "checkCode"}>
        <label className="menu-label" htmlFor={inputId}>{t("signIn.code")}</label>
        <p className="account-name-hint">
            {rich("signIn.codeSent", {address: <strong className="account-email-address">{code.address}</strong>})}
        </p>
        <div className="account-name-row">
            <input id={inputId}
                   className="field account-name-input account-code-input"
                   inputMode="numeric"
                   autoComplete="one-time-code"
                   maxLength={CODE_LENGTH * 2}
                   placeholder="123456"
                   value={draft}
                   onChange={(e) => setDraft(e.target.value)}/>
            <button type="submit" className="button button-mini button-action account-name-save" disabled={!canCheck}>
                {t(code.intent === "link" ? "signIn.link" : "common.signIn")}
            </button>
        </div>
        <div className="account-email-actions">
            <button type="button" className="account-text-button" disabled={busy}
                    onClick={() => void store.sendCode(code.address, code.intent)}>
                {t("signIn.newCode")}
            </button>
            <button type="button" className="account-text-button" disabled={busy} onClick={() => store.cancelCode()}>
                {t("signIn.otherAddress")}
            </button>
        </div>
    </form>
}
