package decision_query

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/protobuf/encoding/protojson"

	arbitrationv1 "github.com/raphoester/clickplanet.lol-backend/generated/proto/arbitration/v1"
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/decision_facts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var (
	ErrUnknownDecision = errors.New("no such decision")
	ErrUnknownBlock    = errors.New("a block of no kind")
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) Decision(ctx context.Context, id uuid.UUID) (*arbitrationv1.GetDecisionResponse, error) {
	var (
		decision  arbitrationv1.GetDecisionResponse
		maxTokens int64
		content   []byte
		err       error
	)
	decision.Facts, err = decision_facts.Scan(q.db.On(ctx).QueryRowContext(ctx, `
		SELECT `+decision_facts.Columns+`, decisions.max_tokens, texts.text, decisions.content, decisions.answer
		FROM decisions JOIN texts ON texts.hash = decisions.schema_hash WHERE decisions.id = $1
	`, id), &maxTokens, &decision.AnswerSchema, &content, &decision.Answer)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", ErrUnknownDecision, id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the decision: %w", err)
	}
	decision.MaxTokens = uint32(maxTokens) //nolint:gosec // a setting of a few thousand.
	if decision.Content, err = shown(content); err != nil {
		return nil, err
	}
	if decision.Instructions, err = q.instructions(ctx, id); err != nil {
		return nil, err
	}
	return &decision, nil
}

func shown(stored []byte) ([]*arbitrationv1.ShownBlock, error) {
	var content arbitrationv1.Content
	if err := protojson.Unmarshal(stored, &content); err != nil {
		return nil, fmt.Errorf("failed to read the content: %w", err)
	}
	blocks := make([]*arbitrationv1.ShownBlock, 0, len(content.GetBlocks()))
	for _, block := range content.GetBlocks() {
		switch kind := block.GetKind().(type) {
		case *arbitrationv1.Block_Text:
			blocks = append(blocks, &arbitrationv1.ShownBlock{Kind: &arbitrationv1.ShownBlock_Text{Text: kind.Text}})
		case *arbitrationv1.Block_Picture:
			sum := sha256.Sum256(kind.Picture.GetData())
			blocks = append(blocks, &arbitrationv1.ShownBlock{Kind: &arbitrationv1.ShownBlock_Picture{
				Picture: &arbitrationv1.PictureShown{
					MediaType: kind.Picture.GetMediaType(), Size: uint64(len(kind.Picture.GetData())),
					Sha256: hex.EncodeToString(sum[:]),
				},
			}})
		case *arbitrationv1.Block_PictureLink:
			blocks = append(blocks, &arbitrationv1.ShownBlock{Kind: &arbitrationv1.ShownBlock_PictureLink{
				PictureLink: kind.PictureLink,
			}})
		case nil:
			return nil, ErrUnknownBlock
		}
	}
	return blocks, nil
}

func (q *PostgresQuery) instructions(ctx context.Context, id uuid.UUID) ([]*arbitrationv1.Instruction, error) {
	rows, err := q.db.On(ctx).QueryContext(ctx, `
		SELECT t.text, i.cached FROM decision_instructions i JOIN texts t ON t.hash = i.hash
		WHERE i.decision_id = $1 ORDER BY i.position
	`, id)
	if err != nil {
		return nil, fmt.Errorf("failed to read the instructions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var instructions []*arbitrationv1.Instruction
	for rows.Next() {
		var instruction arbitrationv1.Instruction
		if err := rows.Scan(&instruction.Text, &instruction.Cached); err != nil {
			return nil, fmt.Errorf("failed to read an instruction: %w", err)
		}
		instructions = append(instructions, &instruction)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the instructions: %w", err)
	}
	return instructions, nil
}
