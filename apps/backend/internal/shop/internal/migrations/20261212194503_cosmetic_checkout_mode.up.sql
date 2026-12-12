-- Only sandbox orders were possible before this migration. Keep the requested
-- mode separate from livemode, which is evidence from a paid InvoicePayment.
ALTER TABLE cosmetic_orders ADD COLUMN checkout_live boolean NOT NULL DEFAULT false;
