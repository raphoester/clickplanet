// Loopback-only entry for the local rehearsal and world commands. The normal backoffice
// keeps its own sign-in flow and uses the same VoidPanel.
import {createPromiseClient} from "@connectrpc/connect"
import {createConnectTransport} from "@connectrpc/connect-web"
import {createRoot} from "react-dom/client"
import {ConfirmAction} from "../src/components/ConfirmAction.tsx"
import {wordsOf} from "../src/refusal.ts"
import {AdminService as VoidAdmin} from "../src/gen/grpc/void/v1/admin_connect.ts"
import {AdminService} from "../src/gen/grpc/planet/v1/admin_connect.ts"
import "../src/index.css"
import {VoidPanel} from "../src/ops/VoidPanel.tsx"
import {WorldVoidPanel} from "../src/ops/WorldVoidPanel.tsx"

const world = location.pathname === "/world"

const operator = location.hash.slice(1)
const transport = createConnectTransport({
    baseUrl: location.origin, useBinaryFormat: true, defaultTimeoutMs: 5000,
    interceptors: [next => request => {
        request.header.set("X-Void-Operator", operator)
        return next(request)
    }],
})
const invasion = createPromiseClient(VoidAdmin, transport)
const planet = createPromiseClient(AdminService, transport)

// Only the disposable world exposes these two methods through its
// authenticated loopback proxy. Use the real wallet and charge limits.
async function supplyPlayers() {
    const {players} = await planet.topPlayers({})
    const accounts = new Set(players.map(player => player.accountId).filter(Boolean))
    for (const accountId of accounts) {
        await planet.grantCharges({
            accountId, refills: 1, spreadClicks: 8, enclosures: 3, bombs: 1, shields: 30,
            viruses: 1, mines: 3, traps: 3, rallies: 1,
        })
    }
    return accounts.size
}

createRoot(document.getElementById("root")!).render(
    <>
        <h1 className="page-title">{world ? "Local world · disposable" : "Void rehearsal"}</h1>
        {world ? <p className="hint">Local session · The live map below belongs only to this test. Close the command to discard it.</p>
            : <p className="hint">Local session · Invitations work on this computer only. Use separate browser profiles for different players.</p>}
        {operator
            ? world ? <>
                <div className="void-buttons">
                    <ConfirmAction label="Give test bonuses" run={supplyPlayers} refusal={wordsOf}
                        question="Give all nine bonuses to each local player who has claimed a tile? Inventory limits apply."
                        said={count => count ? `Supplied ${count} local ${count === 1 ? "player" : "players"}.`
                            : "Claim a free tile on the globe first, then try again."}/>
                </div>
                <WorldVoidPanel invasion={invasion}/>
            </> : <VoidPanel invasion={invasion} playerURL={location.origin + "/join"}/>
            : <p>Open the operator address printed by the rehearsal command.</p>}
    </>,
)
