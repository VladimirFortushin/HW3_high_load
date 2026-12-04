package processor

import (
	"context"
	"errors"

	"stream-analytics/internal/analytics"
)

var ErrQueueFull = errors.New("event queue is full")

type Processor struct {
	analyzer *analytics.Analyzer

	events  chan analytics.MetricEvent
	results chan analytics.Analysis
}

func NewProcessor(
	analyzer *analytics.Analyzer,
	bufferSize int,
) *Processor {
	if bufferSize <= 0 {
		bufferSize = 1000
	}

	return &Processor{
		analyzer: analyzer,
		events:   make(chan analytics.MetricEvent, bufferSize),
		results:  make(chan analytics.Analysis, bufferSize),
	}
}

func (p *Processor) Submit(
	ctx context.Context,
	event analytics.MetricEvent,
) error {
	select {
	case p.events <- event:
		return nil

	case <-ctx.Done():
		return ctx.Err()

	default:
		return ErrQueueFull
	}
}

func (p *Processor) Results() <-chan analytics.Analysis {
	return p.results
}

func (p *Processor) Run(ctx context.Context) {
	go func() {
		defer close(p.results)

		for {
			select {
			case <-ctx.Done():
				return

			case event := <-p.events:
				result := p.analyzer.Process(event)

				select {
				case p.results <- result:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
}
