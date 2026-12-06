package application

import (
	"context"
	"errors"
	"testing"

	"sms-parser/internal/domain"
)

type fixedExtractor struct{ result domain.Result }

func (f fixedExtractor) Extract(string) domain.Result { return f.result }

func TestExecuteRejectsUnexpectedStatusBeforeAppend(t *testing.T) {
	for _, status := range []string{"", "pending"} {
		t.Run("status_"+status, func(t *testing.T) {
			parser := Parse{
				Extractor: fixedExtractor{domain.Result{Status: status}},
				Store: storeFunc(func(context.Context, domain.Attempt) error {
					t.Fatal("invalid result reached storage")
					return nil
				}),
			}
			got, err := parser.Execute(context.Background(), "sms-17", "тест")
			if err == nil || errors.Is(err, ErrStoreUnavailable) || got != (domain.Attempt{}) {
				t.Fatalf("unexpected result for status %q: attempt=%+v err=%v", status, got, err)
			}
		})
	}
}
