package domain

import (
	"context"
	"regexp"
	"strings"
)

// Attempt pairs one parse result with the stable ID supplied by the gateway.
type Attempt struct {
	MessageID string
	Result    Result
}

var (
	messageIDFormat = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	numericIDPart   = regexp.MustCompile(`[0-9]+(?:[._-][0-9]+)*`)
	messageIDUUID   = regexp.MustCompile(`(?:^|[._-])[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}$`)
)

// ValidMessageID checks the ID format and rejects obvious phone and card number
// shapes. The gateway is responsible for issuing IDs independent of user data.
func ValidMessageID(id string) bool {
	if !messageIDFormat.MatchString(id) {
		return false
	}
	if uuid := messageIDUUID.FindStringIndex(id); uuid != nil {
		id = id[:uuid[0]]
	}
	for _, part := range numericIDPart.FindAllString(id, -1) {
		digits := 0
		for _, group := range strings.FieldsFunc(part, func(c rune) bool {
			return c == '.' || c == '_' || c == '-'
		}) {
			if possiblePrivateNumber(len(group)) {
				return false
			}
			digits += len(group)
		}
		if possiblePrivateNumber(digits) {
			return false
		}
	}
	return true
}

func possiblePrivateNumber(digits int) bool {
	return digits == 11 || digits == 16
}

type Extractor interface {
	Extract(string) Result
}

type ResultStore interface {
	Append(context.Context, Attempt) error
}
