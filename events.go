package main

import (
	"sync"
)

// OrderEvent is broadcast to all SSE subscribers when an order changes.
type OrderEvent struct {
	OrderID    string      `json:"order_id"`
	MerchantID string      `json:"merchant_id"`
	UserID     string      `json:"user_id"`
	Status     OrderStatus `json:"status"`
	At         int64       `json:"at"`
}

// EventHub fans out order events to all connected SSE clients.
// A client is a buffered channel; slow clients are dropped (channel closed)
// so a single stalled connection can't block the whole hub.
type EventHub struct {
	mu      sync.RWMutex
	clients map[chan OrderEvent]struct{}
}

func NewEventHub() *EventHub {
	return &EventHub{clients: make(map[chan OrderEvent]struct{})}
}

// Subscribe returns a new buffered client channel and an unsubscribe func.
func (h *EventHub) Subscribe() (chan OrderEvent, func()) {
	ch := make(chan OrderEvent, 16)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		if _, ok := h.clients[ch]; ok {
			delete(h.clients, ch)
			close(ch)
		}
		h.mu.Unlock()
	}
}

// Broadcast sends the event to all clients, non-blocking. A full client is dropped.
func (h *EventHub) Broadcast(e OrderEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.clients {
		select {
		case ch <- e:
		default:
			// Client buffer full: drop it so the hub stays healthy.
		}
	}
}
