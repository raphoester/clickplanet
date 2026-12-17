import {timeOf} from "../components/time.ts"

// Shared with cptime.Permanent. The request fits the chat history's signed 32-bit seconds.
export const PERMANENT = 2_147_483_647
export const NEVER = Date.parse("9999-12-31T23:59:59Z")

export function permanent(until: Date | undefined): boolean {
    return until?.getTime() === NEVER
}

export function endOf(until: Date): string {
    return permanent(until) ? "permanently" : `until ${timeOf(until)}`
}
