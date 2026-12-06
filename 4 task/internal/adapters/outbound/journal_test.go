package outbound

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"sms-parser/internal/domain"
)

func TestJournalAppendsAcrossConcurrentRequestsAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.jsonl")
	const requests = 50
	for run := 0; run < 2; run++ {
		j, err := OpenJournal(path)
		if err != nil {
			t.Fatal(err)
		}
		var group sync.WaitGroup
		for i := 0; i < requests; i++ {
			group.Add(1)
			go func(i int) {
				defer group.Done()
				err := j.Append(context.Background(), domain.Attempt{
					MessageID: fmt.Sprintf("%d-%d", run, i),
					Result:    domain.Result{Status: "parsed", Operation: "unblock", CardLast4: "0007"},
				})
				if err != nil {
					t.Error(err)
				}
			}(i)
		}
		group.Wait()
		if err := j.Close(); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewScanner(bytes.NewReader(data))
	seen := make(map[string]bool)
	for lines.Scan() {
		var record map[string]string
		if err := json.Unmarshal(lines.Bytes(), &record); err != nil {
			t.Fatal(err)
		}
		id := record["message_id"]
		if len(record) != 4 || id == "" || seen[id] || record["status"] != "parsed" ||
			record["operation"] != "unblock" || record["card_last4"] != "0007" {
			t.Fatalf("invalid or duplicate entry: %+v", record)
		}
		seen[id] = true
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2*requests {
		t.Fatalf("got %d entries, want %d", len(seen), 2*requests)
	}
}

type shortWriter struct {
	calls        int
	bytesWritten int
	err          error
}

func (w *shortWriter) Write(line []byte) (int, error) {
	w.calls++
	if w.calls == 1 {
		return w.bytesWritten, w.err
	}
	return len(line), nil
}

func (*shortWriter) Close() error { return nil }

func TestJournalStopsAfterPartialWrite(t *testing.T) {
	fault := errors.New("test disk failure")
	for _, injected := range []error{nil, fault} {
		writer := &shortWriter{bytesWritten: 5, err: injected}
		journal := &Journal{file: writer}
		attempt := domain.Attempt{MessageID: "sms-1", Result: domain.Result{Status: "manual_review", Reason: "missing_card"}}
		if err := journal.Append(context.Background(), attempt); !errors.Is(err, io.ErrShortWrite) {
			t.Fatalf("append: %v", err)
		}
		if err := journal.Append(context.Background(), attempt); !errors.Is(err, ErrIncompleteLine) {
			t.Fatalf("append after partial write: %v", err)
		}
		if journal.Ready() || writer.calls != 1 {
			t.Fatal("journal accepted an append after a partial write")
		}
	}
}

func TestJournalRecoversAfterZeroBytesWritten(t *testing.T) {
	writer := &shortWriter{err: errors.New("test disk failure")}
	journal := &Journal{file: writer}
	attempt := domain.Attempt{MessageID: "sms-1", Result: domain.Result{Status: "manual_review", Reason: "missing_card"}}
	if err := journal.Append(context.Background(), attempt); err == nil || journal.Ready() {
		t.Fatalf("first append: ready=%v, error=%v", journal.Ready(), err)
	}
	if err := journal.Append(context.Background(), attempt); err != nil || !journal.Ready() {
		t.Fatalf("second append: ready=%v, error=%v", journal.Ready(), err)
	}
}

func TestJournalRejectsIncompleteTailAtStartup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "interrupted.jsonl")
	complete := []byte("{\"message_id\":\"old\",\"status\":\"manual_review\",\"reason\":\"missing_card\"}\n")
	interrupted := append(append([]byte(nil), complete...), []byte(`{"message`)...)
	if err := os.WriteFile(path, interrupted, 0600); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0644); err != nil {
			t.Fatal(err)
		}
	}
	if journal, err := OpenJournal(path); !errors.Is(err, ErrIncompleteLine) {
		if journal != nil {
			if closeErr := journal.Close(); closeErr != nil {
				t.Log(closeErr)
			}
		}
		t.Fatalf("open incomplete journal: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(data, interrupted) {
		t.Fatalf("journal modified at startup: %v", err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("incomplete journal permissions were not restricted")
		}
	}
	if err := os.Truncate(path, int64(len(complete))); err != nil {
		t.Fatal(err)
	}
	journal, err := OpenJournal(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := journal.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestJournalRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "attempts.jsonl")
	target := filepath.Join(dir, "target.jsonl")
	if err := os.Symlink(target, path); err != nil {
		if runtime.GOOS == "windows" {
			t.Skip("creating symlinks requires additional Windows privileges")
		}
		t.Fatal(err)
	}
	journal, err := OpenJournal(path)
	if journal != nil {
		if err := journal.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err == nil {
		t.Fatal("opened symbolic link as journal")
	}
	if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("created the target of an inactive journal link")
	}
}
