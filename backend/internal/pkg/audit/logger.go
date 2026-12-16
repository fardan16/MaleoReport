package audit

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Event struct {
	Timestamp time.Time `json:"timestamp"`
	Action    string    `json:"action"`
	ActorID   int64     `json:"actor_id"`
	Target    string    `json:"target"`
	Detail    string    `json:"detail,omitempty"`
}

type Logger struct {
	ch   chan Event
	wg   sync.WaitGroup
	once sync.Once
	file *os.File
}

func NewLogger(filePath string, bufferSize int) (*Logger, error) {
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}

	l := &Logger{
		ch:   make(chan Event, bufferSize),
		file: f,
	}
	l.wg.Add(1)
	go l.worker()

	return l, nil
}

func (l *Logger) Log(action string, actorID int64, target, detail string) {
	if l == nil {
		return
	}
	ev := Event{
		Timestamp: time.Now().UTC(),
		Action:    action,
		ActorID:   actorID,
		Target:    target,
		Detail:    detail,
	}

	select {
	case l.ch <- ev:
	default:
		// Lewati jika buffer penuh agar tidak menghambat request HTTP
	}
}

func (l *Logger) worker() {
	defer l.wg.Done()
	enc := json.NewEncoder(l.file)
	for ev := range l.ch {
		if err := enc.Encode(ev); err != nil {
			log.Printf("audit log write error: %v", err)
		}
	}
}

func (l *Logger) Close() error {
	if l == nil {
		return nil
	}
	var err error
	l.once.Do(func() {
		close(l.ch)
		l.wg.Wait()
		err = l.file.Close()
	})
	return err
}
