package visit_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/raphoester/countryclicker-backend/internal/funnel/internal/visit"
)

var (
	guest = uuid.UUID{15: 9}
	at    = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
)

func TestOnlyAShortPlainWordIsKeptOfTheSource(t *testing.T) {
	for source, kept := range map[string]string{
		"t":                     "t",
		" Y ":                   "y",
		"":                      "",
		"MrPeter_PT":            "mrpeter_pt",
		" pl-stream ":           "pl-stream",
		"a b":                   "",
		"<script>":              "",
		"émile":                 "",
		strings.Repeat("a", 32): strings.Repeat("a", 32),
		strings.Repeat("a", 33): "",
	} {
		t.Run(source, func(t *testing.T) {
			arrival := visit.NewArrival(guest, at, "countryclicker.com", source, "")

			assert.Equal(t, visit.Arrival{Guest: guest, At: at, Host: "countryclicker.com", Source: kept}, arrival)
		})
	}
}

func TestOnlyAHostIsKeptOfTheHostAndOfTheReferrer(t *testing.T) {
	for sent, kept := range map[string]string{
		"www.google.com":                    "www.google.com",
		"Discord.COM":                       "discord.com",
		"":                                  "",
		"https://www.google.com/search?q=a": "",
		"example.com:8080":                  "",
		"exämple.com":                       "",
		strings.Repeat("a", 254):            "",
	} {
		t.Run(sent, func(t *testing.T) {
			arrival := visit.NewArrival(guest, at, sent, "", sent)

			assert.Equal(t, visit.Arrival{Guest: guest, At: at, Host: kept, Referrer: kept}, arrival)
		})
	}
}
