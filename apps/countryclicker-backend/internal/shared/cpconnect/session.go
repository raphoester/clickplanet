package cpconnect

// SessionHeader carries the guest's token on every call: a header and not a cookie, so the page on either of the game's
// domains calls one API host.
const SessionHeader = "X-Session-Token"
