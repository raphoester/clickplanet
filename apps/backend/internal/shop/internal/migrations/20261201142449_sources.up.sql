-- Where each page's buyer came from: an opaque tag the page sends (a marketing mail's visit sends "mail:<mail id>").
-- The shop counts the pages opened and paid per tag, and never reads one. None for a page opened before, or with none.
ALTER TABLE checkouts ADD COLUMN source text;
-- The tag of the checkout a payment paid: a week's page, or a month's or a year's first invoice. None for a renewal,
-- which pays for no page opened.
ALTER TABLE payments ADD COLUMN source text;

CREATE INDEX checkouts_source ON checkouts (source) WHERE source IS NOT NULL;
CREATE INDEX payments_source ON payments (source) WHERE source IS NOT NULL;
