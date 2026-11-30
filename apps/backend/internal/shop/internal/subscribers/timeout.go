package subscribers

import "time"

// A call to the flags module answers at once; a refund is two or three calls to Stripe.
const Timeout = 30 * time.Second
