import type {RefObject} from "react"
import BonusIcon, {type BonusKind} from "@clickplanet/ui/BonusIcon.tsx"
import {CHARGE_KINDS, type ChargeKind, type Charges} from "../../domain/match.ts"

type InventoryProps = {
    charges: Charges
    armed: ChargeKind | undefined
    onToggle: (kind: ChargeKind) => void
    // The bar, for what is said over it.
    bar?: RefObject<HTMLDivElement>
}

// ClickPlanet's inventory bar (Inventory), with its drawings (BonusIcon), trimmed to the six charges a box holds: a
// square with no word in it each, its count in a pill on its corner. A press uses the refill at once, switches spread,
// enclose or shield on for the next clicks, aims the virus or the bomb, or puts it away. One at a time.
export function Inventory({charges, armed, onToggle, bar}: InventoryProps) {
    return (
        <div className="hud-slots" ref={bar}>
            {CHARGE_KINDS.map((kind) => (
                <ChargeSlot key={kind} kind={kind} count={charges[kind]} on={armed === kind} onToggle={() => onToggle(kind)}/>
            ))}
        </div>
    )
}

const NAMES: Record<ChargeKind, string> = {refill: "Refill", spread: "Spread", enclose: "Enclose", shield: "Shield", virus: "Virus", bomb: "Bomb"}

// ClickPlanet's drawing of each charge.
const ICONS: Record<ChargeKind, BonusKind> = {
    refill: "refill", spread: "spreadClicks", enclose: "encloseClicks", shield: "shields", virus: "virus", bomb: "bomb",
}

function ChargeSlot({kind, count, on, onToggle}: {kind: ChargeKind, count: number, on: boolean, onToggle: () => void}) {
    const state = on ? "On" : count === 0 ? "Empty" : "Ready"
    return (
        <button
            className={`inventory-slot inventory-slot--${kind} panel-box${on ? " inventory-slot--on" : ""}${count === 0 ? " inventory-slot--empty" : ""}`}
            aria-label={`${NAMES[kind]}: ${count}, ${state}`}
            aria-pressed={kind === "refill" ? undefined : on}
            disabled={count === 0 && !on}
            onClick={onToggle}
        >
            <span className="inventory-box"><BonusIcon kind={ICONS[kind]}/></span>
            <span className="inventory-count">{count}</span>
        </button>
    )
}
