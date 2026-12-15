// What the page showed its player once, kept on the account (backend docs/guides.md): a tutorial step, a notice, a
// moment. A guide keys each thing it showed, and keeps when it showed it.
export const GUIDES = [
    "leaderboard",
    "fortify",
    "bonusWon",
    "bonusUsed",
    "recruiterWelcome",
    "mission",
    "battle",
    "battleTeaser",
    "round",
    "streak",
    "streakFreeze",
    "worldGrew",
    "clip",
    "flagPlayed",
    "videoLoss",
    "flagSubmission",
    "flagRow",
    "clash",
    "loopClash",
    "flagClash",
] as const

export type Guide = typeof GUIDES[number]

export type Mark = {guide: Guide, key: string, at: number}

// The marks a call takes at once, and the bytes of a key: the server refuses more.
export const MARKS_PER_CALL = 500
export const KEY_BYTES = 200

// The newest marks of a guide the server keeps.
export const KEPT_PER_GUIDE = 50

export interface GuidesBackend {
    // None while the page has no account: a guest has none before its first click.
    marks(): Promise<Mark[] | undefined>

    // False while the page has no account: the marks wait for one.
    mark(marks: readonly Mark[]): Promise<boolean>

    // Each time the page starts holding an account: a guest's first click mints one.
    listenForAccount(onAccount: () => void): () => void
}

// A page that never holds an account: fake mode's.
export const NO_ACCOUNT_GUIDES: GuidesBackend = {
    marks: async () => undefined,
    mark: async () => false,
    listenForAccount: () => () => {},
}
