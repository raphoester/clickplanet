import {PlanetAdmin} from "../clients.ts"
import {Revert, RevertState} from "../gen/grpc/planet/v1/admin_pb.ts"
import {countOf} from "../support/labels.ts"
import {dateOf} from "./actions.ts"
import {Caller} from "./caller.ts"
import {Actor, actorOf} from "./history.ts"

export type Reverted = {touched: number, held: number, restored: number, shields: number}
export type PastRevert = {id: string, askedAt: Date, dryRun: boolean, state: RevertState, by: Actor, counts: Reverted}

export function pending({state}: PastRevert): boolean {
    return state === RevertState.WAITING || state === RevertState.RUNNING
}

// The server can have given back some tiles even if it did not finish. Only a completed dry run can authorize a revert.
export function problemOf(revert: PastRevert | undefined): string | undefined {
    if (revert === undefined) return "This revert is no longer in the last 20. Check the history before trying again."
    switch (revert.state) {
    case RevertState.DONE:
    case RevertState.WAITING:
    case RevertState.RUNNING:
        return undefined
    case RevertState.FAILED:
        return "The revert failed. Check the counts below for any tiles already restored."
    case RevertState.STOPPED:
        return "The server stopped while the revert ran. Check the map before trying again."
    default:
        return "The server returned an unknown revert state. Read the history again."
    }
}

// The player's last reverts, the newest first.
export async function revertsOf(planet: PlanetAdmin, caller: Caller, signal?: AbortSignal): Promise<PastRevert[]> {
    const {reverts} = await planet.getReverts(caller, {signal})
    return reverts.map(each => ({
        id: each.revertId, askedAt: dateOf(each.askedAt), dryRun: each.dryRun, state: each.state,
        by: actorOf(each.operatorAccountId, each.client), counts: countsOf(each),
    }))
}

function countsOf(revert: Revert): Reverted {
    return {touched: revert.touched, held: revert.held, restored: revert.restored, shields: revert.shields}
}

export function stateWords(state: RevertState): string {
    switch (state) {
    case RevertState.WAITING:
        return "Waits its turn"
    case RevertState.RUNNING:
        return "Reads the season's ledger"
    case RevertState.DONE:
        return "Done"
    case RevertState.FAILED:
        return "Failed"
    case RevertState.STOPPED:
        return "Stopped: the server stopped while it ran"
    default:
        return "Unknown state"
    }
}

// What a revert that ended found, and what it gave back unless it was a dry run.
export function countWords(past: PastRevert): string {
    const {touched, held, restored, shields} = past.counts
    const found = `${countOf(touched, "tile")} touched, ${held} held`
    const struck = shields > 0 ? `, ${countOf(shields, "shield")}` : ""
    return past.dryRun ? `${found}${struck}` : `${found}, ${restored} given back${struck}`
}
