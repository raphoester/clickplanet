# The boxes (`internal/boxes/`)

**The boxes module offers the boxes, takes the catch, and pays nothing.** It tells each box caught
(`boxes.v1.BoxClaimed`); the bonuses module draws what the box holds and pays it through planet's wallet ([The
bonuses](bonuses.md)). It is downstream of planet and speaks planet's language alone (`cmd/api/modules_test.go` pins
it).

## How a box is offered

- **The server picks who gets a box, and that is the whole design.** A box broadcast to everyone is caught by the
  fastest client, and that is a script every time: it reads the event off the stream and answers in 20 ms while a
  person is still moving the mouse. So an offer is **addressed**: it is sent down one caller's stream, and nobody else
  sees it or can claim it. A box goes only to a caller with the boxes' stream open.
- **Every caller is on a schedule of its own.** One server-wide ticker drawing one winner made each player's rate
  `1/(interval × players)`: a box every couple of minutes at ten players, one an hour at three hundred. What a player
  gets must not depend on how many others are online. The schedule is one due time per caller and one sweep for
  everybody, not a timer each.
- **The wait is drawn evenly between `minInterval` and `maxInterval`, for feel, not defence**: a script does not
  predict the schedule, it watches the stream.
- **A box missed brings the next one at `missRetry`, once.** A second miss in a row waits the ordinary window, or a tab
  that never catches would collect a box every `missRetry` forever.
- **A box caught starts the next wait at the claim, not at the spend**: a bomb held for an hour does not hold back every
  other box for an hour.
- **Only callers who clicked within `activeWithin` are offered anything.** A tab left open overnight is not playing. A
  caller whose turn comes while away loses the slot rather than banking it, or it would get a box the instant it came
  back.
- **A schedule outlives its stream by `forgetAfter`.** Otherwise a reload draws a fresh wait, and a player could reload
  until it got a short one.
- **`maxBoxesPerHour` caps what a caller can catch.** A script catches every box it is offered where a person catches
  some, so the worst case is a number chosen, not a function of reflexes. Past the cap the slot is lost. The cap sits
  above what a person catching every box would get.
- **A caller is an entrant**: the account when the click token is linked, its scope otherwise. Twenty tabs are one
  entrant on one schedule, all sent the box. Two signed-in players behind one address are two entrants. **The guests
  behind an address are one entrant**: a guest account is free to make, and a schedule each would be a box each per
  private tab.
- **The page opens the boxes' stream with the token it clicks with, and opens it again when a planet call carried
  another**: the stream and the claim must name the same entrant.
- **The antibot still hears the scope**: the box facts report the claiming request's scope, since the catcher judges and
  bans a network.
- **`box_offered` carries no kind**: the box is a question mark until it is caught, and the boxes do not know the kind.

## The claim

- **The offer is the state, so there is no crypto.** The registry remembers who it offered what, so the token is random
  bytes and the map is the check.
- **A claim answers `NotFound` and says nothing about why.** "No such token" against "not yours" is what a script
  guessing tokens would measure.
- **`ClaimBox` is session-gated but not throttled.** A bonus is spent only as clicks, and clicks need a session, so the
  box should not be a way to widen an allowance without proving anything. A claim already needs a token the server
  addressed to the caller: spending a click token on it would be backwards.
- **A claim is refused while the map is frozen, before the box is spent.** A slot that comes due while frozen is lost.
- **`ClaimBox` answers nothing of what the box held.** The reward reaches the page on planet's stream
  ([Charges](charges.md)), about a second after the catch.

## What it asks of planet

- **Activity: planet's `ClickTried`.** The group keeps the bonuses module's old name (`bonuses-clicks`), so it goes on
  where that module left the stream. A click with no account is not heard: nothing could pay a box to it.
- **The freeze: planet's `GetFreeze`**, at each claim.
- **No room: a box comes whatever the hand holds**, and a full hand is offered boxes that pay nothing. Keeping "no box
  for a full hand" would need the bonuses' weights, and the boxes cannot ask the bonuses module, which hears them (a
  cycle). Asking planet's room instead would teach the boxes planet's kinds and still miss the kinds weighed 0.

## A box caught, told

- **`BoxClaimed` goes through the module's outbox**: a box caught told is a box caught paid, and a fact Redis refused
  would be a charge lost.
- **It is told at the catch, not at the payment**, so a box that pays nothing still counts for the missions and the
  `Loot` titles.
- **A box is taken from memory before it is told.** A record that fails loses the box and answers an error, not
  `NotFound`.
- **A box in flight is memory only**: the schedules, the offers and the hourly counts. A restart gives everyone a fresh
  schedule.
- **The groups that heard the old facts kept their names** and read the old streams first (`cpredis.SubscribeMoved`).

## Its rule sets

- **The boxes keep rule sets of their own, named like planet's** and played by name by the gamemaster. The waits and the
  cap are the set's, read at each sweep, so a set taken reaches every caller within a second.
- **`offerTtl` must outlast the flight the page draws.**
- **Promo cites these values by path (`boxes.<path>`)** in the cards it keeps ([Promo](promo.md)): renaming a path needs
  a migration of promo's stored cards.
