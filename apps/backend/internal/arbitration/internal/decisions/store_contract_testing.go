//go:build testing

package decisions

import (
	"time"

	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
)

type StoreContractSuite struct {
	suite.Suite

	NewStore func() Storage
}

var contractAt = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func contractDecision() Snapshot {
	return Snapshot{
		ID: DecisionID{15: 1}, Task: "example.report", Subject: "report-1", Origin: Live,
		Model: "claude-haiku-5-5", Effort: "medium", MaxTokens: 4000,
		Instructions: []Instruction{{Text: "Judge it."}, {Text: "# The policy", Cached: true}},
		Content: &arbitrationv1.Content{Blocks: []*arbitrationv1.Block{
			{Kind: &arbitrationv1.Block_Text{Text: "Report 1."}},
			{Kind: &arbitrationv1.Block_Picture{Picture: &arbitrationv1.Picture{MediaType: "image/png", Data: []byte("png")}}},
			{Kind: &arbitrationv1.Block_PictureLink{PictureLink: &arbitrationv1.PictureLink{Url: "https://example.com/a.gif"}}},
		}},
		Schema: `{"type":"object"}`, Answer: `{"id":"msg_1"}`, StopReason: "end_turn",
		Usage: Usage{Input: 3000, CacheWrite: 10, CacheRead: 2500, Output: 300}, Dollars: 0.0005,
		AskedAt: contractAt, AnsweredAt: contractAt.Add(2 * time.Second),
	}
}

func (s *StoreContractSuite) equal(want, got Snapshot) {
	s.True(proto.Equal(want.Content, got.Content), "%v", got.Content)
	want.Content, got.Content = nil, nil
	s.Equal(want, got)
}

func (s *StoreContractSuite) TestADecisionNeverSavedIsNone() {
	_, err := s.NewStore().Decision(s.T().Context(), DecisionID{15: 9})

	s.Require().ErrorIs(err, ErrUnknownDecision)
}

func (s *StoreContractSuite) TestADecisionIsReadBackAsSent() {
	store := s.NewStore()
	decision, err := contractDecision().Restore()
	s.Require().NoError(err)

	s.Require().NoError(store.Save(s.T().Context(), decision))

	kept, err := store.Decision(s.T().Context(), DecisionID{15: 1})
	s.Require().NoError(err)
	s.equal(contractDecision(), kept.TakeSnapshot())
}

func (s *StoreContractSuite) TestAnErasedDecisionKeepsItsFacts() {
	store := s.NewStore()
	decision, err := contractDecision().Restore()
	s.Require().NoError(err)
	s.Require().NoError(store.Save(s.T().Context(), decision))

	s.Require().NoError(store.Save(s.T().Context(), decision.Erased(contractAt.Add(time.Hour))))

	kept, err := store.Decision(s.T().Context(), DecisionID{15: 1})
	s.Require().NoError(err)
	want := contractDecision()
	want.Content, want.Answer, want.ErasedAt = &arbitrationv1.Content{}, "", contractAt.Add(time.Hour)
	s.equal(want, kept.TakeSnapshot())
}
