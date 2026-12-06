package outbound

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"

	"sms-parser/internal/adapters/resultjson"
	"sms-parser/internal/domain"
)

var ErrIncompleteLine = errors.New("journal ends with an incomplete line")

// Journal serializes all appends made by this process to its results file.
type Journal struct {
	mu      sync.Mutex
	file    io.WriteCloser
	lastErr error
	partial bool
}

func OpenJournal(path string) (*Journal, error) {
	// The journal directory must be writable only by trusted operators.
	info, err := os.Lstat(path)
	if err == nil && !info.Mode().IsRegular() {
		return nil, errors.New("journal must be a regular file")
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := checkJournal(file, path); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return &Journal{file: file}, nil
}

func checkJournal(file *os.File, path string) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	pathInfo, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || !pathInfo.Mode().IsRegular() || !os.SameFile(info, pathInfo) {
		return errors.New("journal must be a regular file")
	}
	if info.Mode()&(os.ModePerm|os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0600 {
		if err := file.Chmod(0600); err != nil {
			return err
		}
	}
	if info.Size() > 0 {
		var last [1]byte
		if _, err := file.ReadAt(last[:], info.Size()-1); err != nil {
			return err
		}
		if last[0] != '\n' {
			return ErrIncompleteLine
		}
	}
	return nil
}

func (j *Journal) Append(ctx context.Context, attempt domain.Attempt) error {
	payload, err := resultjson.Payload(attempt)
	if err != nil {
		return err
	}
	line, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	line = append(line, '\n')

	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file == nil {
		return os.ErrClosed
	}
	if j.partial {
		return ErrIncompleteLine
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	n, err := j.file.Write(line)
	if n != len(line) {
		if n > 0 {
			j.partial = true
		}
		err = errors.Join(err, fmt.Errorf("%w: %d of %d bytes", io.ErrShortWrite, n, len(line)))
	}
	j.lastErr = err
	return err
}

func (j *Journal) Ready() bool {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.file != nil && j.lastErr == nil
}

func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file == nil {
		return nil
	}
	err := j.file.Close()
	j.file = nil
	return err
}
