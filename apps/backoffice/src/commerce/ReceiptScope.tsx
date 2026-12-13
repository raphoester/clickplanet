import {ExcludedReceipts} from "../gen/grpc/shop/v1/admin_pb.ts"

export function ReceiptScope({excluded}: {excluded?: ExcludedReceipts}) {
    if (!excluded) return <p role="alert">This server cannot separate live and test payments. Live figures are unavailable.</p>
    return <>
        <p className="commerce-warning">{import.meta.env.MODE === "demo"
            ? <strong>Demo data. Figures are simulated.</strong>
            : "Verified live payments only."} Excluded {excluded.test} test and {excluded.unknown} unclassified direct receipts.</p>
        {excluded.unknown > 0 && <p className="hint">Unclassified payments have no recorded Stripe mode. Payer counts and gross may omit real purchases.</p>}
    </>
}
