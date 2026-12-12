import type {AccountState} from "../account/accountStore.ts"

export function buyerOf(state: AccountState) {
    return state.kind === "ready" && state.me.linked.length ? state : undefined
}

type Buyer = ReturnType<typeof buyerOf>

// The profile (and thus the id) can arrive after sign-in. AccountStore keeps the same Me while loading it,
// and replaces Me on a new sign-in, even if the linked providers are identical.
export function sameBuyer(a: Buyer, b: Buyer): boolean {
    if (a?.accountId && b?.accountId) return a.accountId === b.accountId
    return a?.me === b?.me
}
