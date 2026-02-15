package service

import (
	"context"
	"sync"
	"time"

	"github.com/wb-go/wbf/zlog"
)

// ClickSaver — синхронная запись клика (реализуется AnalyticsService)
type ClickSaver interface {
	RecordClick(ctx context.Context, linkID int, userAgent, ipAddress string) error
}

type clickEvent struct {
	linkID    int
	userAgent string
	ipAddress string
}

type ClickWorker struct {
	saver ClickSaver
	ch    chan clickEvent
	wg    sync.WaitGroup

	stopCtx context.Context
	stopFn  context.CancelFunc
}

func NewClickWorker(saver ClickSaver, bufferSize, workers int) *ClickWorker {
	stopCtx, stopFn := context.WithCancel(context.Background())

	w := &ClickWorker{
		saver:   saver,
		ch:      make(chan clickEvent, bufferSize),
		stopCtx: stopCtx,
		stopFn:  stopFn,
	}

	for i := 0; i < workers; i++ {
		w.wg.Add(1)
		go w.process()
	}

	zlog.Logger.Info().
		Int("workers", workers).
		Int("buffer", bufferSize).
		Msg("click worker pool started")

	return w
}

func (w *ClickWorker) process() {
	defer w.wg.Done()

	for e := range w.ch {
		select {
		case <-w.stopCtx.Done():
			zlog.Logger.Warn().Msg("worker interrupted by shutdown timeout")
			return
		default:
		}
		ctx, cancel := context.WithTimeout(w.stopCtx, 5*time.Second)

		if err := w.saver.RecordClick(ctx, e.linkID, e.userAgent, e.ipAddress); err != nil {
			zlog.Logger.Error().Err(err).
				Int("link_id", e.linkID).
				Msg("failed to record click")
		}
		cancel()
	}
}

func (w *ClickWorker) RecordAsync(linkID int, userAgent, ipAddress string) {
	//TODO: отбрасывать сообщения с логом /ждать с таймаутом/ блокироваться на записи?
	select {
	case w.ch <- clickEvent{
		linkID:    linkID,
		userAgent: userAgent,
		ipAddress: ipAddress,
	}:
	default:
		zlog.Logger.Warn().Int("link_id", linkID).Msg("click buffer full, event dropped")
	}
}

func (w *ClickWorker) Shutdown(ctx context.Context) {
	zlog.Logger.Info().Msg("shutting down click workers, draining buffer...")
	close(w.ch)

	done := make(chan struct{})
	go func() {
		w.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		zlog.Logger.Info().Msg("click workers stopped, all events drained")
	case <-ctx.Done():
		remaining := len(w.ch)
		zlog.Logger.Warn().Int("events_lost", remaining).Msg("shutdown timeout reached, cancelling remaining workers")
		w.stopFn()
		<-done
		zlog.Logger.Info().Msg("click workers force-stopped")
	}
}
