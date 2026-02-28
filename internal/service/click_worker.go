package service

import (
	"context"
	"sync"
	"time"

	"github.com/wb-go/wbf/logger"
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
	log   logger.Logger
	ch    chan clickEvent
	wg    sync.WaitGroup
	once  sync.Once

	stopCtx context.Context
	stopFn  context.CancelFunc
}

func NewClickWorker(saver ClickSaver, bufferSize, workers int, log logger.Logger) *ClickWorker {
	stopCtx, stopFn := context.WithCancel(context.Background())

	w := &ClickWorker{
		saver:   saver,
		log:     log,
		ch:      make(chan clickEvent, bufferSize),
		stopCtx: stopCtx,
		stopFn:  stopFn,
	}

	for i := 0; i < workers; i++ {
		w.wg.Add(1)
		go w.process()
	}

	log.LogAttrs(context.Background(), logger.InfoLevel, "click worker pool started",
		logger.Int("workers", workers),
		logger.Int("buffer", bufferSize),
	)

	return w
}

func (w *ClickWorker) process() {
	defer w.wg.Done()

	for e := range w.ch {
		select {
		case <-w.stopCtx.Done():
			w.log.Warn("worker interrupted by shutdown timeout")
			return
		default:
		}
		ctx, cancel := context.WithTimeout(w.stopCtx, 5*time.Second)

		if err := w.saver.RecordClick(ctx, e.linkID, e.userAgent, e.ipAddress); err != nil {
			w.log.LogAttrs(ctx, logger.ErrorLevel, "failed to record click",
				logger.String("error", err.Error()),
				logger.Int("link_id", e.linkID),
			)
		}
		cancel()
	}
}

func (w *ClickWorker) RecordAsync(linkID int, userAgent, ipAddress string) {
	select {
	case w.ch <- clickEvent{
		linkID:    linkID,
		userAgent: userAgent,
		ipAddress: ipAddress,
	}:
	default:
		w.log.LogAttrs(context.Background(), logger.WarnLevel, "click buffer full, event dropped",
			logger.Int("link_id", linkID),
		)
	}
}

func (w *ClickWorker) Shutdown(ctx context.Context) {
	w.once.Do(func() {
		w.log.Info("shutting down click workers, draining buffer...")
		close(w.ch)

		done := make(chan struct{})
		go func() {
			w.wg.Wait()
			close(done)
		}()

		select {
		case <-done:
			w.log.Info("click workers stopped, all events drained")
		case <-ctx.Done():
			remaining := len(w.ch)
			w.log.LogAttrs(ctx, logger.WarnLevel,
				"shutdown timeout reached, cancelling remaining workers",
				logger.Int("events_lost", remaining),
			)
			w.stopFn()
			<-done
			w.log.Info("click workers force-stopped")
		}
	})
}
