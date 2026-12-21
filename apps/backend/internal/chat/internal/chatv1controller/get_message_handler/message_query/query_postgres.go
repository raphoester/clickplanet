package message_query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	chatv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/chat/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/chat/internal/messages"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var ErrNoMessage = errors.New("no message kept under this id")

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

const message = `
	SELECT messages.account_id, messages.text, messages.sent_at, messages.country, messages.room, removals.removed_at,coalesce(removals.decision_id,''),
		COALESCE(gifs.url, ''), COALESCE(gifs.width, 0), COALESCE(gifs.height, 0)
	FROM messages
	LEFT JOIN removals ON removals.message_id = messages.id
	LEFT JOIN gifs ON gifs.message_seq = messages.seq
	WHERE messages.id = $1
	ORDER BY messages.seq DESC
	LIMIT 1
`

func (q *PostgresQuery) Message(ctx context.Context, id string) (*chatv1.GetMessageResponse, error) {
	var (
		account    uuid.NullUUID
		text       string
		sentAt     time.Time
		country    string
		room       string
		decisionID string
		removedAt  sql.NullTime
		gif        = &chatv1.Gif{}
	)
	err := q.db.On(ctx).QueryRowContext(ctx, message, id).
		Scan(&account, &text, &sentAt, &country, &room, &removedAt, &decisionID, &gif.Url, &gif.Width, &gif.Height)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %q", ErrNoMessage, id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the message: %w", err)
	}

	answer := &chatv1.GetMessageResponse{
		DecisionId: decisionID, MessageId: id,
		SentAt:    timestamppb.New(sentAt),
		CountryId: country,
	}
	if account.Valid {
		answer.AccountId = account.UUID.String()
	}
	answer.FlagRoom, answer.ClashRoom = messages.Room(room).Wire()
	if removedAt.Valid {
		answer.RemovedAt = timestamppb.New(removedAt.Time)
	}
	if gif.GetUrl() != "" {
		answer.Body = &chatv1.GetMessageResponse_Gif{Gif: gif}
	} else {
		answer.Body = &chatv1.GetMessageResponse_Text{Text: text}
	}
	return answer, nil
}
