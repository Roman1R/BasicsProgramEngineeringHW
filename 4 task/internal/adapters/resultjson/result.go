package resultjson

import (
	"errors"

	"sms-parser/internal/domain"
)

type parsed struct {
	MessageID string `json:"message_id"`
	Status    string `json:"status"`
	Operation string `json:"operation"`
	CardLast4 string `json:"card_last4"`
}

type manualReview struct {
	MessageID string `json:"message_id"`
	Status    string `json:"status"`
	Reason    string `json:"reason"`
}

// Payload selects the same allowlisted representation for HTTP and JSONL.
func Payload(attempt domain.Attempt) (any, error) {
	result := attempt.Result
	if !domain.ValidMessageID(attempt.MessageID) || !result.Valid() {
		return nil, errors.New("invalid parse attempt")
	}
	if result.Status == "parsed" {
		return parsed{attempt.MessageID, result.Status, result.Operation, result.CardLast4}, nil
	}
	return manualReview{attempt.MessageID, result.Status, result.Reason}, nil
}
