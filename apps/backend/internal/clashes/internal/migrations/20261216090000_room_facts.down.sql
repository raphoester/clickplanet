DELETE FROM outbox WHERE event IN ('clashes.v1.ClashPlayerJoined', 'clashes.v1.ClashPlayerLeft', 'clashes.v1.ClashPlayerKicked', 'clashes.v1.ClashBetChanged', 'clashes.v1.ClashBetsLocked');
