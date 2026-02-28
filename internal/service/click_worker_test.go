package service

import (
	"context"
	"testing"
	"time"

	"github.com/stpnv0/Shortener/internal/service/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/wb-go/wbf/logger"
)

func TestRecordAsync_Success(t *testing.T) {
	saver := mocks.NewMockClickSaver(t)
	log := newTestLogger(t)

	saver.EXPECT().
		RecordClick(mock.Anything, 1, "Mozilla/5.0", "127.0.0.1").
		Return(nil)

	w := NewClickWorker(saver, 10, 1, log)

	w.RecordAsync(1, "Mozilla/5.0", "127.0.0.1")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	w.Shutdown(ctx)
}

func TestRecordAsync_BufferFull(t *testing.T) {
	log, err := logger.InitLogger("slog", "test", "test")
	assert.NoError(t, err)

	// Create a ClickSaver mock that blocks until its context is cancelled
	saver := mocks.NewMockClickSaver(t)
	saver.EXPECT().
		RecordClick(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(ctx context.Context, _ int, _ string, _ string) {
			// Block until the context passed by the worker is cancelled
			<-ctx.Done()
		}).
		Return(nil).
		Maybe()

	// bufferSize=1, workers=1
	w := NewClickWorker(saver, 1, 1, log)

	// First event goes to the worker goroutine (or stays in buffer)
	w.RecordAsync(1, "ua", "ip")
	// Give the worker time to pick up the first event
	time.Sleep(50 * time.Millisecond)

	// Fill the buffer
	w.RecordAsync(2, "ua", "ip")

	// This one should be dropped (buffer full)
	w.RecordAsync(3, "ua", "ip")

	// Shut down — timeout fires, stopFn() cancels the context passed to RecordClick
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	w.Shutdown(ctx)
}

func TestShutdown_DrainsBuffer(t *testing.T) {
	saver := mocks.NewMockClickSaver(t)
	log := newTestLogger(t)

	var processed int
	saver.EXPECT().
		RecordClick(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Run(func(_ context.Context, _ int, _ string, _ string) {
			processed++
		}).
		Return(nil).
		Times(3)

	w := NewClickWorker(saver, 100, 1, log)

	w.RecordAsync(1, "ua1", "ip1")
	w.RecordAsync(2, "ua2", "ip2")
	w.RecordAsync(3, "ua3", "ip3")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	w.Shutdown(ctx)

	assert.Equal(t, 3, processed)
}
