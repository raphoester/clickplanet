# A guest's first sign-in earns a refill (`grant_sign_in_refill_usecase`)

**A new player gets one refill charge, once per account.** Newcomers left at the moment their start bank ran dry, and
the client asks a guest to sign in at that moment. A sign-in takes about ten seconds, which gives back two clicks; the
refill gives a full bank.

- **The bonuses module hears player, not auth** (`player.v1.PlayerCreated`), and pays through planet's
  `GrantCharges`. No game module reads auth's sign-ins. Its consumer group keeps planet's name
  (`planet-charges-players`), so it goes on where planet's subscriber left the stream.
- **Once per account.** The grant's id is derived from the account (`bonuses.SignInGrantOf`, a UUIDv5), and planet
  keeps it with the grant. So an event told twice pays once. The id must never change: a test pins it, or every refill
  granted before would be granted again.
- **Only a new player earns it.** A profile is made once per account: when a guest links its first identity, or when
  a sign-in makes a new account. A sign-in to an account that exists, a join by a verified address, a second provider
  or a sign-out and back makes no profile. So each refill needs a new identity: a Google or Discord account, or a
  mailbox that is not disposable, whatever form of it is typed ([One mailbox, one player](mailboxes.md)).
- **Farming wins little.** The refill fills the player's own bank. A guest also spends from its network's shared guest
  bank ([Rate limiting](rate-limiting.md)), so what the refills of one network's guests buy is bounded by that one
  bank.
- **It is a plain refill charge**, kept up to `charges.refill.held`, so a full hand gets nothing more. It is spent
  with the click token minted after the sign-in, which is linked, so it fills the account's bank, never the guests'
  shared one.
- **The rule is the bonuses' `signInRefill`**, on in every set. Off, nobody earns it, and `GetGrantRules` tells the
  client, which then promises no full bank. The rule in force when the event is heard decides.
