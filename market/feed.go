package market

import (
	"sync"
)

type Feed struct {
	subscribers map[string][]chan *KLine
	mu          sync.RWMutex
}

func NewFeed() *Feed {
	return &Feed{
		subscribers: make(map[string][]chan *KLine),
	}
}

func (f *Feed) Subscribe(symbol string) <-chan *KLine {
	f.mu.Lock()
	defer f.mu.Unlock()

	ch := make(chan *KLine, 100)
	f.subscribers[symbol] = append(f.subscribers[symbol], ch)
	return ch
}

func (f *Feed) Publish(kline *KLine) {
	f.mu.RLock()
	subs := f.subscribers[kline.Symbol]
	channels := make([]chan *KLine, len(subs))
	copy(channels, subs)
	f.mu.RUnlock()

	for _, ch := range channels {
		select {
		case ch <- kline:
		default:
		}
	}
}

func (f *Feed) Unsubscribe(symbol string, ch chan *KLine) {
	f.mu.Lock()
	defer f.mu.Unlock()

	subs := f.subscribers[symbol]
	for i, sub := range subs {
		if sub == ch {
			f.subscribers[symbol] = append(subs[:i], subs[i+1:]...)
			break
		}
	}
}
