# The mailroom

**A Cloudflare Worker (`clickplanet-mailroom`), in Go built to WebAssembly, with one `email` handler: a dumb pipe.**
Email Routing can only forward a mail, drop it or hand it to a Worker. So this Worker posts every mail to `support@`,
`support+<note id>@` and `news@` to the backend, raw, and does what the backend's answer says. Reading the mail (the
note, the words, the quoted history) is the backend's (see its [Support](../../backend/docs/support.md#answering-a-note)).

- **The HTTP transport reads and closes the original mail stream.** The Worker passes along the envelope's raw
  size so it can send attachments without first buffering a whole message in WebAssembly. A read failure is temporary.
- **The backend's answer decides**:
  - **202**: kept in its note. Done.
  - **Any other 2xx: a stray mail**, which no note keeps (a mail to `support@` or `news@` itself, a reply to a note
    with no address left, a mail the backend cannot read). It is forwarded to `OPERATOR_ADDRESS`, as it came. Only a
    202 ends a mail unseen, so a wrong `MAILROOM_URL` that answers 200 loses nothing.
  - **413**: rejected for good; the sender is told it is too large.
  - **Anything else, or no answer, is a temporary failure**, so the sending server tries again later. The backend down
    or refusing the secret loses no reply. A failed forward is the same.
- **`MAILROOM_SECRET` is a Worker secret, and the backend's `support.mailroom.secret`.** The two must be equal.
- **`OPERATOR_ADDRESS` is a Worker secret too**: not secret, but a mailbox, and this repository is public. It must be a
  verified destination address of Email Routing, or every forward fails.
- **workers-go's email package is on its main branch, not in a release**, so `go.mod` pins a commit.
- **The build is close to the free plan's cap**: about 2.8 MB gzipped, against 3 MB. A dependency that grows it past
  the cap fails the deploy. A mail costs a few ms of CPU warm and tens on a cold start, inside the free plan's limit.
- **Deploy by hand** (`make deploy`): it changes rarely. It builds from this directory alone.

## Why a forward, and not a stray mail kept in the backend

A stray mail is rare, and most of it is spam. Kept in the backend, it would be a concept of its own (a table, a
store, a prune of the sender's address, a read, a backoffice view) for spam, unfiltered. Forwarded, it is one status
and one branch, and the operator's mailbox filters the spam. The cost: the operator answers it from that mailbox, not
from the backoffice.

## Cloudflare set-up

1. Turn on Email Routing for `clickplanet.lol` (its MX point to Cloudflare), with **Subaddressing** on, so
   `support+<id>@` reaches the rule of `support@`.
2. Add a routing rule `support@clickplanet.lol` → the Worker `clickplanet-mailroom`.
3. Add a routing rule `news@clickplanet.lol` → the same Worker. The marketing mails go from `news@` with Reply-To
   `support@`, so a mail to `news@` itself is a stray, forwarded to the operator.
4. Verify `OPERATOR_ADDRESS` as a destination address (Email Routing, Destination addresses).
5. Email Sending sends from `noreply@` (sign-in codes), `support@` and `news@`: the domain is onboarded, and the REST
   API takes any sender on it.
