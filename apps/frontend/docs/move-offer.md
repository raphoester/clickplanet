# The move offer

**A payment that opens a flag offers its account, once, to move every tile it holds to that flag.** The server refuses
every map write of the account until it answers (the backend's [The move offer](../../backend/docs/move-offer.md)). A
guest is never offered one: only an account pays.

- **A hard window**: no ×, no Escape, no click on the backdrop. **Each answer asks once more** ("Sure? You can't change
  this later."), since neither answer can be undone.
- **The offer is read at each open of the planet stream and again at `rules_changed`**: a battle's lock holds it back,
  and the server starts it when the lock lifts. `move_offer_changed`, sent only to the account's streams, shows or
  closes the window on every tab.
- **A refused play that carries the `MoveOffer` detail is how a tab that missed the stream learns of the offer.** The
  page reads the offer, rolls the click back, keeps the charge in the hand, and says nothing else: the window does.
- **Each read is numbered, and an older answer is dropped.** An answer refused `FailedPrecondition` was given on
  another tab: the offer is gone, and nothing is said.

## In fake mode

`offerMove(country = "gb-wls", tiles)` opens the window, and every fake play is refused until it is answered.
