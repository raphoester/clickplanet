# The reach

While the rules in force hold `reach`, a take lands only next to the flag's land or at the far end of a bridge from it
(the rule and why: the backend's [The reach](../../backend/docs/reach.md)). The page draws the bridges, rings what the
player can take and stops a click elsewhere.

- **The page follows `GetChargeRules.reach`**, read again on `rules_changed`.
- **The board's bridges file is read once, the first time the reach plays** (`bridges.ts`). A file written for a map of
  another size is refused.
- **A bridge is a dotted arc of dots the same size at every zoom**, rising over the sea as far as it is long, so an
  ocean crossing reads as a voyage and a strait as a hop. All of them are drawn while the reach plays, none once it
  stops.
- **What the player can take is a `Front` over an adjacency that counts a bridge's far end as touching**: the same white
  ring as a first visit's front ([The front](front-guide.md)).
- **A click elsewhere is stopped on the page**: nothing is sent, and the meter says "Take a tile next to your land". The
  server may still refuse a click the page let through (`ReachRefusal`): it is rolled back and told the same way.
- **The fake backend refuses no click out of reach**: `playReach()` plays the page's side alone. Check the refusal on
  the local stack.
