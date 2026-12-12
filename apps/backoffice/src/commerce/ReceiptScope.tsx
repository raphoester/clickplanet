import {ExcludedReceipts} from "../gen/grpc/shop/v1/admin_pb.ts"

export function ReceiptScope({excluded}: {excluded?: ExcludedReceipts}) {
    if (!excluded) return <p role="alert">This server cannot separate live and test payments. Live figures are unavailable.</p>
    if (import.meta.env.MODE === "demo") return <p className="commerce-warning">Demo data. Figures are simulated.</p>
    return <>
        <p className="commerce-warning">Verified live payments only. Excluded {excluded.test} test and {excluded.unknown} unclassified.</p>
        {excluded.unknown > 0 && <p className="hint">Unclassified payments have no recorded Stripe mode. Payer counts and gross may omit real purchases.</p>}
    </>
}
