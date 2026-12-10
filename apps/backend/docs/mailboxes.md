# One mailbox, one player (`accounts.MailboxOf`)

**Every form of an address that reaches one inbox is one identity.** When the identity was the address in lower case,
`johndoe@gmail.com`, `john.doe@gmail.com`, `johndoe+1@gmail.com` and `johndoe@googlemail.com` were four signed-in
accounts out of one inbox, each with the faster refill and a sign-in refill. That was the free way around the
disposable-domain block.

- **`MailboxOf` cuts what the provider ignores**: for the listed providers, a `+` and what follows it; for Gmail, the
  dots too, and `googlemail.com` is `gmail.com`. Gmail alone ignores dots. A name the rule would empty (`+x@gmail.com`)
  is kept whole.
- **It folds a list of providers, never every domain.** Elsewhere a `+` may be part of a real name, and a mailbox that
  matches signs in: a wrong fold would sign a stranger in to another player's account. A custom domain is its own
  mailbox.
- **The listed providers are safe to fold** because none allows a `+` in a name of its own. An address with one is
  either an alias of the name before it, or reaches nobody and no code arrives.
- **A domain added to the list needs a migration that folds the kept rows again.** Without one, an identity kept
  before keeps its old mailbox, and a new form of its address makes a new account.
- **Every verified address keeps its mailbox** (`identities.mailbox`), Google's and Discord's too, and the oldest
  identity holding a mailbox owns it. So a form of an address joins its owner's account, and a link of it from
  another account is refused (see [Auth](auth.md)).
- **An email identity's subject is the mailbox; its `email` is the address as typed**, where every code goes, so a
  player's filter on `jane+game@gmail.com` still catches the codes.
- **The code budget is per mailbox**, so three forms of one address are one inbox to fill.
- **An identity that gave up its mailbox has the subject `alias:<account>:<address>`.** The fold of the rows kept
  before this rule gave each mailbox to its oldest identity. The others keep their address, so the operator's
  `SearchPlayersByEmail` still finds them, but no sign-in asks for that subject.

**What it cannot see**: a domain not in the list, relay services that hand out random addresses (none is in the
disposable list), and a second mailbox. Playing several accounts in turns is the rotator's
([Anti-bot](antibot.md)).
