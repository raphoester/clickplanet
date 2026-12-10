# What a refill does to the bucket

**A refill is a full bank the player can spend**: it gives what the player lacks of one, its bank's size less the
emptiest bucket it spends from (`lack`). A refill comes from a box, the coins' shop, or a guest's first sign-in ([A
guest's first sign-in](sign-in-refill.md)).

- **It fills the bank**: the account's bucket and, for a guest, its scope's guests' bucket. The guests on one network
  are one bank, so a refill that left theirs empty would refill nothing. A guest's boxes are offered per scope already,
  so this is no new allowance.
- **It gives the scope's bucket what it gave, never more, and never past its capacity** (`Buckets.Ceiling`,
  `Limiter.Add`). The scope's bucket is shared with everyone behind the address, so filling it would refill all of
  them. Leaving it alone broke a household on 2026-10-23: two signed-in players on one IPv6 /64 drained the scope one
  bank per refill, until it was the tighter bucket and the refill filled a bank already full and was refused.
  `TestARefillGivesABankWhenTheNetworksBucketIsTheTighter` replays that household.
- **`Fill` and `Add` are additive**: nothing that never calls them can tell they exist. This matters because the same
  limiter type throttles the chat and the session mints.
- **A full bank is refused before the charge is touched** (`ErrBankFull`, `FailedPrecondition`). Full is a lack of 0,
  the same reading the client shows as full. The client checks first; the server's check is what holds.
- **The answer carries the full budget and the charges**, so the meter jumps at once.
- **`UseRefill` is session-gated and not throttled**: holding the refill the server granted is the gate.
