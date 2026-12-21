CREATE TYPE payment_return_route AS ENUM ('provider', 'shekels');
CREATE TABLE payment_returns (
    payment_id text PRIMARY KEY REFERENCES payments(id),
    route payment_return_route NOT NULL
);
CREATE TRIGGER payment_returns_append_only BEFORE UPDATE OR DELETE ON payment_returns
    FOR EACH ROW EXECUTE FUNCTION keep_wallet_history();

INSERT INTO payment_returns(payment_id,route) SELECT payment_id,'shekels' FROM wallet_direct_returns;
