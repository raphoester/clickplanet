package internal_repair_streak_handler_test

import (
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/types/known/timestamppb"

	progressionv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/progression/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/accounts"
	"github.com/raphoester/clickplanet.lol-backend/internal/progression/internal/progressionv1controller/internal_repair_streak_handler"
)

func TestMalformedGrantFailsBeforeADecision(t *testing.T) {
	handler := internal_repair_streak_handler.New(nil)
	at := time.Date(2026, 12, 22, 23, 50, 0, 0, time.UTC)
	for name, invalidate := range map[string]func(*progressionv1.InternalRepairStreakRequest){
		"unknown account":  func(m *progressionv1.InternalRepairStreakRequest) { m.AccountId = "" },
		"empty grant":      func(m *progressionv1.InternalRepairStreakRequest) { m.GrantId = "" },
		"oversized grant":  func(m *progressionv1.InternalRepairStreakRequest) { m.GrantId = strings.Repeat("x", 65) },
		"invalid loss day": func(m *progressionv1.InternalRepairStreakRequest) { m.LostOn = "2026-02-31" },
		"missing spend":    func(m *progressionv1.InternalRepairStreakRequest) { m.AgreedAt = nil },
		"missing expiry":   func(m *progressionv1.InternalRepairStreakRequest) { m.ExpiresAt = nil },
	} {
		t.Run(name, func(t *testing.T) {
			grant := &progressionv1.InternalRepairStreakRequest{
				AccountId: accounts.AccountID{15: 1}.String(), GrantId: "shekels:test", LostOn: "2026-12-22",
				AgreedAt: timestamppb.New(at), ExpiresAt: timestamppb.New(at.Add(10 * time.Minute)),
			}
			invalidate(grant)
			_, err := handler.RepairStreak(t.Context(), connect.NewRequest(grant))
			assert.Equal(t, connect.CodeInvalidArgument, connect.CodeOf(err))
		})
	}
}
