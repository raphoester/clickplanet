-- NULL means no verified receipt mode. Neither an account nor an ID prefix is proof.
-- Leave earlier rows and payments written by an older binary unclassified.
ALTER TABLE payments ADD COLUMN livemode boolean;
ALTER TABLE cosmetic_orders ADD COLUMN livemode boolean;
