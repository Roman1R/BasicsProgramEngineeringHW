package application

import (
	"context"
	"errors"
	"fmt"

	"sms-parser/internal/domain"
)

var ErrStoreUnavailable = errors.New("result store unavailable")

type Parse struct {
	Extractor domain.Extractor
	Store     domain.ResultStore
}

func (p Parse) Execute(ctx context.Context, messageID, text string) (domain.Attempt, error) {
	if !domain.ValidMessageID(messageID) {
		return domain.Attempt{}, errors.New("invalid message ID")
	}
	attempt := domain.Attempt{MessageID: messageID, Result: p.Extractor.Extract(text)}
	if !attempt.Result.Valid() {
		return domain.Attempt{}, errors.New("unexpected parse result")
	}
	if err := p.Store.Append(ctx, attempt); err != nil {
		return domain.Attempt{}, fmt.Errorf("%w: %w", ErrStoreUnavailable, err)
	}
	return attempt, nil
}
