import {PlanetAdmin} from "../clients.ts"
import {Revert, RevertState} from "../gen/grpc/planet/v1/admin_pb.ts"
import {countOf} from "../support/labels.ts"
import {dateOf, refusalOf} from "./actions.ts"
import {Caller} from "./caller.ts"
import {Actor, actorOf} from "./history.ts"

export type Reverted = {touched: number, held: number, restored: number, shields: number}
export type PastRevert = {id: string, askedAt: Date, dryRun: boolean, state: RevertState, by: Actor, counts: Reverted}

// A revert reads the season's whole ledger in the background, a minute or more, so the page reads it again until it ends.
export const REVERT_READ_MS = 2_000

// A revert that ended without giving back what it held, in the operator's words.
export class RevertEnded extends Error {}

export function revertRefusal(err: unknown): string {
    return err instanceof RevertEnded ? err.message : refusalOf("revert", err)
}

// Asks the revert, then reads it until it ends. `onState` hears where it stands at each read.
export async function revert(
    planet: PlanetAdmin, caller: Caller, dryRun: boolean, onState: (state: RevertState) => void, signal?: AbortSignal,
): Promise<Reverted> {
    const {revertId} = await planet.revertPlayer({...caller, dryRun}, {signal})
    for (;;) {
        const {reverts} = await planet.getReverts(caller, {signal})
        const kept = reverts.find(each => each.revertId === revertId)
        if (kept === undefined) throw new RevertEnded("The server lists this revert no more: read the past reverts again.")
        onState(kept.state)
        switch (kept.state) {
        case RevertState.DONE:
            return countsOf(kept)
        case RevertState.FAILED:
            throw new RevertEnded("The revert failed, and forgot no take: the server's log says why. Run it again.")
        case RevertState.STOPPED:
            throw new RevertEnded("The server stopped while the revert ran, and it forgot no take. Run it again.")
        case RevertState.WAITING:
        case RevertState.RUNNING:
        case RevertState.UNSPECIFIED:
            break
        }
        await new Promise(resolve => setTimeout(resolve, REVERT_READ_MS))
        signal?.throwIfAborted()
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
        return "Reads the season's ledger, a minute or more"
    case RevertState.DONE:
        return "Done"
    case RevertState.FAILED:
        return "Failed"
    case RevertState.STOPPED:
        return "Stopped: the server stopped while it ran"
    case RevertState.UNSPECIFIED:
        return "In a state this page does not know"
    }
}

// What a revert that ended found, and what it gave back unless it was a dry run.
export function countWords(past: PastRevert): string {
    const {touched, held, restored, shields} = past.counts
    const found = `${countOf(touched, "tile")} touched, ${held} held`
    const struck = shields > 0 ? `, ${countOf(shields, "shield")}` : ""
    return past.dryRun ? `${found}${struck}` : `${found}, ${restored} given back${struck}`
}
