package queue

import (
	"context"
	"os"
	"strconv"
	"sync"
	"time"
)

type Task struct {
	Payload any
}

type Handler func(context.Context, Task) error

type WorkerPool struct {
	queue      chan Task
	workerCnt  int
	handler    Handler
	wg         sync.WaitGroup
	cancelFunc context.CancelFunc
}

func NewWorkerPool(handler Handler, queueSize int, defaultWorkers int) *WorkerPool {
	if queueSize <= 0 {
		queueSize = 1000
	}
	workerCnt := defaultWorkers
	if v := os.Getenv("WORKER_COUNT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			workerCnt = n
		}
	}
	if workerCnt <= 0 {
		workerCnt = 4
	}

	return &WorkerPool{
		queue:     make(chan Task, queueSize),
		workerCnt: workerCnt,
		handler:   handler,
	}
}

func (p *WorkerPool) Start(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	p.cancelFunc = cancel
	for i := 0; i < p.workerCnt; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case task := <-p.queue:
					_ = p.handler(ctx, task) // trate erro se precisar
				}
			}
		}()
	}
}

func (p *WorkerPool) Stop() {
	if p.cancelFunc != nil {
		p.cancelFunc()
	}
	p.wg.Wait()
}

func (p *WorkerPool) Enqueue(task Task) bool {
	select {
	case p.queue <- task:
		return true
	default:
		return false
	}
}

func (p *WorkerPool) QueueUsage() int  { return len(p.queue) }
func (p *WorkerPool) WorkerCount() int { return p.workerCnt }

func ExampleHandler(ctx context.Context, t Task) error {
	// processar transação
	time.Sleep(10 * time.Millisecond)
	return nil
}
