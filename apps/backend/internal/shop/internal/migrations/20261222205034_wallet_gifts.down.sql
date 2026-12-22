LOCK TABLE wallet_gifts IN ACCESS EXCLUSIVE MODE;
DO $$
BEGIN
    IF EXISTS (SELECT FROM wallet_gifts) THEN
        RAISE EXCEPTION 'Cannot discard Shekel gifts';
    END IF;
END $$;
DROP TABLE wallet_gifts;
