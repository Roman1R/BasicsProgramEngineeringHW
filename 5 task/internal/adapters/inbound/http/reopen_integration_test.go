package httpadapter

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"reflect"
	"testing"

	"sms-parser/internal/adapters/outbound"
)

func TestJournalHistoryAcrossHandlerRestart(t *testing.T) {
	first, path := openTestJournal(t)
	post := func(j *outbound.Journal, id, text string, want map[string]string) {
		t.Helper()
		handler := wiredHandler(j, new(bytes.Buffer))
		body, err := json.Marshal(parseRequest{MessageID: id, Text: text})
		if err != nil {
			t.Fatal(err)
		}
		response := doRequest(handler, "POST", parsePath, gateway, string(body))
		var got map[string]string
		if response.Code != http.StatusOK {
			t.Fatalf("%s: HTTP %d: %s", id, response.Code, response.Body)
		}
		if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: response %v, want %v (err=%v)", id, got, want, err)
		}
	}
	parsed := map[string]string{"message_id": "sms-before", "status": "parsed", "operation": "unblock", "card_last4": "0007"}
	manual := map[string]string{"message_id": "sms-after", "status": "manual_review", "reason": "ambiguous_card"}
	post(first, "sms-before", "Разблокируйте карту 0007", parsed)
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := outbound.OpenJournal(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := second.Close(); err != nil {
			t.Error(err)
		}
	})
	post(second, "sms-after", "Заблокируйте карты 1234 и 5678", manual)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(raw, []byte("\n"))
	if len(lines) != 3 || len(lines[2]) != 0 {
		t.Fatalf("want two complete JSONL records, got %q", raw)
	}
	for i, want := range []map[string]string{parsed, manual} {
		var got map[string]string
		if err := json.Unmarshal(lines[i], &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("record %d: got %v, want %v (err=%v)", i+1, got, want, err)
		}
	}
}
