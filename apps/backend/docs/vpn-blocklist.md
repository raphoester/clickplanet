# VPN blocklist

**`Click` alone is refused (`PermissionDenied`, HTTP 403) from a vendored VPN range.** Reads and streams are not: a
VPN user still loads the planet and watches it live. That also keeps a false positive readable: the page works and
says why. The refusal sits before the throttle (see [Rate limiting](rate-limiting.md)).

- **It exists for the rate limiter.** The scope's bucket and a ban's scope key on an address, and a VPN is the
  cheapest fresh address. It raises the floor; it does not close the door. A residential proxy is in no public list,
  and [Sessions](sessions.md) close that gap. Chasing a complete list is a treadmill.
- **The lists are vendored and embedded, never fetched at boot** (`internal/shared/cpipblock/cpdata`). A boot that
  fails when GitHub is down is worse than a list that ages between deploys. Refresh with `make vpn-lists` and commit.
- **X4BNet's lists work from ASN ownership, so the `vpn` list folds in other sources**: each provider's own server
  list, hostnames pulled from VPN apps, Tor's exits, and every range registered under a name in `VPN_NETNAMES` (RIPE
  and ARIN). **The names are how Firefox's VPN is caught**: its egress is Mozilla's space announced by Fastly, so no
  ASN list finds it, and it gives each session its own /64, a fresh bucket and ban scope each time.
- **Cloudflare WARP is a list of its own, `warp`**, built from Cloudflare's own data. No other list holds it, and a
  WARP client can take a new /64 every few seconds.
- **Apple's iCloud Private Relay egress is taken out of `warp`** (`cmd/prefixdiff`): Cloudflare runs part of Private
  Relay from the same blocks. The older lists still refuse nearly all of Private Relay's IPv4 egress (X4BNet's `vpn`
  list holds it), so an iPhone with Private Relay is refused on an IPv4-only network.
- **`includeDatacenters` is on in production, and off by default.** It catches a self-hosted VPN on a VPS, but plain
  traffic leaves from hosting ranges too: it holds most of Private Relay's IPv4 egress. `blocked_clicks{list}` is per
  list so each list's cost shows. `vpnBlocklist.allow` beats every list.
- **IPv4 and IPv6 are kept in separate sorted slices.** An IPv4 address in its v4-mapped form sits inside
  `::ffff:0:0/96`, so one ordering would let a short v6 prefix swallow every IPv4 address.
- **The `X-Real-IP` caveat matters more here.** Anything that reaches the backend's port directly sends its own
  header and passes the block. Caddy replaces the header on every route, so the backend port must never be exposed.
