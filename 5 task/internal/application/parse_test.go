package application

import (
	"context"
	"errors"
	"testing"

	"sms-parser/internal/domain"
)

type storeFunc func(context.Context, domain.Attempt) error

func (s storeFunc) Append(ctx context.Context, attempt domain.Attempt) error {
	return s(ctx, attempt)
}

func TestExecuteRequiresStorageBeforeSuccess(t *testing.T) {
	storageErr := errors.New("test disk failure")
	want := domain.Attempt{MessageID: "sms-42", Result: domain.Result{
		Status: "parsed", Operation: "unblock", CardLast4: "0007",
	}}
	parse := Parse{Extractor: domain.Rules{}, Store: storeFunc(func(_ context.Context, attempt domain.Attempt) error {
		if attempt != want {
			t.Fatalf("stored %+v, want %+v", attempt, want)
		}
		return storageErr
	})}
	got, err := parse.Execute(context.Background(), want.MessageID, "Разблокируйте карту 0007")
	if got != (domain.Attempt{}) || !errors.Is(err, ErrStoreUnavailable) || !errors.Is(err, storageErr) {
		t.Fatalf("got %+v and %v", got, err)
	}
}

type extractorFunc func(string) domain.Result

func (f extractorFunc) Extract(text string) domain.Result { return f(text) }

func TestExecuteRejectsInvalidResultFieldsBeforeAppend(t *testing.T) {
	for name, result := range map[string]domain.Result{
		"operation": {Status: "parsed", Operation: "private-marker", CardLast4: "0007"},
		"card":      {Status: "parsed", Operation: "block", CardLast4: "1111222233330007"},
		"reason":    {Status: "manual_review", Reason: "private-marker"},
	} {
		t.Run(name, func(t *testing.T) {
			parse := Parse{
				Extractor: extractorFunc(func(string) domain.Result { return result }),
				Store: storeFunc(func(context.Context, domain.Attempt) error {
					t.Fatal("invalid result reached storage")
					return nil
				}),
			}
			got, err := parse.Execute(context.Background(), "sms-42", "Тест")
			if err == nil || errors.Is(err, ErrStoreUnavailable) || got != (domain.Attempt{}) {
				t.Fatal("invalid result did not produce an internal processing error")
			}
		})
	}
}
