package event

import (
	"fmt"
	"sync"
)

// 事件处理
type Event struct {
	Name string
	Data interface{}
}

type Handler func(Event)

type eventBus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

var EventBus = NewEvenBus()

// New Init
func NewEvenBus() *eventBus {
	return &eventBus{
		handlers: make(map[string][]Handler),
	}
}

// Subscribe
func (eb *eventBus) Subscribe(name string, handler Handler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	eb.handlers[name] = append(eb.handlers[name], handler)
}

// Publish
func (eb *eventBus) Publish(name string, data interface{}) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()
	if handlers, ok := eb.handlers[name]; ok {
		ev := Event{Name: name, Data: data}
		for _, handler := range handlers {
			fmt.Println("GoRoutine Start...")
			//用goroutine实现非阻塞异步调用
			go handler(ev)
		}
	}
}
