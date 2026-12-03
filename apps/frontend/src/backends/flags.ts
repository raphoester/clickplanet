import type {ListedFlag, Pin} from "../domain/flags.ts"
import type {MyFlags, Submission} from "../domain/flagSubmissions.ts"
import type {CheckoutTarget} from "../domain/shop.ts"
import type {UploadOptions} from "./support.ts"

export interface FlagLister {
    // fresh: past the browser's copy of the last answer, for a read after the list changed.
    listFlags(fresh: boolean): Promise<ListedFlag[]>
}

export type FlagHandlers = {
    // Each connection's first message: what changed while the stream was closed is only in a read of the list.
    onOpened: () => void
    // A flag opened, closed or renamed, as it is now.
    onChanged: (flag: ListedFlag) => void
}

// The flags module's stream, open while it is listened to.
export interface FlagStream {
    listenForFlags(handlers: FlagHandlers): () => void
}

export type SubmittedFlag = {
    name: string
    uploadId: string
    pin: Pin
    // One of the account's submissions that waits, which this one replaces.
    replaces?: string
    // The code of the recording of the game's library its flag takes as its anthem.
    anthem?: string
}

export interface FlagSubmitter {
    // The id SubmitFlag takes, once the picture is up.
    uploadPicture(file: Blob, options?: UploadOptions): Promise<string>
    submitFlag(submitted: SubmittedFlag): Promise<Submission>
    // The submissions, the newest first, and the flags held; none for a guest.
    myFlags(): Promise<MyFlags>
    // Asks a person to look again at the judge's rejection: the submission waits again.
    appealSubmission(id: string): Promise<Submission>
    // The anthem of a flag the account holds, by the code of its recording; none takes it off. A SubmissionRefusedError
    // when the server refuses it: "guest" for a flag the account does not hold, "off" for a removed one.
    setAnthem(flag: string, anthem: string | undefined): Promise<void>
    // Spends a held credit's time on the target, as a payment would. A CreditRefusedError when the server refuses it.
    useCredit(credit: string, target: CheckoutTarget): Promise<void>
}

// The server refused it: the credit was used, or the target takes none now.
export class CreditRefusedError extends Error {
    constructor(options?: {cause?: unknown}) {
        super("the flags module refused the credit", options)
        this.name = "CreditRefusedError"
    }
}

// The server refused it for good: the operator rejected it, a person was asked already, or its picture is gone.
export type AppealRefusal = "refused"

export class AppealRefusedError extends Error {
    constructor(public readonly refusal: AppealRefusal, options?: {cause?: unknown}) {
        super(`the flags module refused the appeal: ${refusal}`, options)
        this.name = "AppealRefusedError"
    }
}

export type SubmissionRefusal = "no-session" | "guest" | "decided" | "invalid" | "off" | "too-many"

// One class and not one per reason: each is said the same way, as one line under the form.
export class SubmissionRefusedError extends Error {
    constructor(public readonly refusal: SubmissionRefusal, options?: {cause?: unknown}) {
        super(`the flags module refused the submission: ${refusal}`, options)
        this.name = "SubmissionRefusedError"
    }
}
