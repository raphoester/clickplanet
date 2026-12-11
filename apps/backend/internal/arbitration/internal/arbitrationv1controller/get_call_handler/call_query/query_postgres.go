package call_query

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
	"github.com/raphoester/clickplanet.lol-backend/internal/arbitration/internal/arbitrationv1controller/call_facts"
	"github.com/raphoester/clickplanet.lol-backend/internal/shared/cppg"
)

var (
	ErrUnknownCall  = errors.New("no such call")
	ErrUnknownBlock = errors.New("a block of no kind")
)

func NewPostgresQuery(db cppg.Conn) *PostgresQuery {
	return &PostgresQuery{db: db}
}

type PostgresQuery struct {
	db cppg.Conn
}

func (q *PostgresQuery) Call(ctx context.Context, id uuid.UUID) (*arbitrationv1.GetCallResponse, error) {
	var (
		call      arbitrationv1.GetCallResponse
		maxTokens int64
		content   []byte
		err       error
	)
	call.Facts, err = call_facts.Scan(q.db.On(ctx).QueryRowContext(ctx, `
		SELECT `+call_facts.Columns+`, calls.max_tokens, texts.text, calls.content, calls.answer
		FROM calls JOIN texts ON texts.hash = calls.schema_hash WHERE calls.id = $1
	`, id), &maxTokens, &call.AnswerSchema, &content, &call.Answer)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", ErrUnknownCall, id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the call: %w", err)
	}
	call.MaxTokens = uint32(maxTokens) //nolint:gosec // a setting of a few thousand.
	if call.Content, err = shown(content); err != nil {
		return nil, err
	}
	if call.Instructions, err = q.instructions(ctx, id); err != nil {
		return nil, err
	}
	return &call, nil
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
		SELECT t.text, i.cached FROM call_instructions i JOIN texts t ON t.hash = i.hash
		WHERE i.call_id = $1 ORDER BY i.position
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
