package subscribers

import "time"

// The internal client waits for ever: a call to the flags module is cut after this, and asked again.
const Timeout = 10 * time.Second
