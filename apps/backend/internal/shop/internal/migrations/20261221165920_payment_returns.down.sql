DO $$
BEGIN
    IF EXISTS (SELECT FROM payment_returns WHERE route='provider') THEN
        RAISE EXCEPTION 'Cannot discard provider refund claims';
    END IF;
END $$;
DROP TABLE payment_returns;
DROP TYPE payment_return_route;
