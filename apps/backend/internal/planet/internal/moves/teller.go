package moves

// Teller tells the account's pages its offer, or none once answered.
type Teller interface {
	Offered(account AccountID, flag string, tiles int)
	Answered(account AccountID)
}
