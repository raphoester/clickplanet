package moves

type Teller interface {
	Changed(account AccountID)
}
