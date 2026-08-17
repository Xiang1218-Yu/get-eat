package main

import (
	"log"
	"time"
)

// Simulator auto-advances non-terminal orders through the lifecycle so the
// delivery flow is visible without manual intervention:
//
//	accepted -> preparing -> delivering -> completed
//
// "pending" is never auto-advanced: the merchant must explicitly accept.
type Simulator struct {
	store *Store
	hub   *EventHub
}

func NewSimulator(store *Store, hub *EventHub) *Simulator {
	return &Simulator{store: store, hub: hub}
}

// Run ticks every few seconds, advancing any order that has dwelled long
// enough in its current state. Runs for the lifetime of the server.
func (sim *Simulator) Run() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		sim.tick()
	}
}

// tick scans live orders and advances those past their dwell threshold.
func (sim *Simulator) tick() {
	snapshot := sim.store.snapshot()
	for _, o := range snapshot.Orders {
		if o.Status.IsTerminal() || o.Status == StatusPending {
			continue
		}
		dwell, ok := statusDwellSeconds[o.Status]
		if !ok {
			continue
		}
		last := o.UpdatedAt
		if len(o.Timeline) > 0 {
			last = o.Timeline[len(o.Timeline)-1].At
		}
		if now()-last < int64(dwell) {
			continue
		}
		sim.advance(o.ID)
	}
}

// advance moves an order to its next status and broadcasts the event.
func (sim *Simulator) advance(orderID string) {
	var event OrderEvent
	var ok bool
	err := sim.store.UpdateOrder(orderID, func(o *Order) {
		next, hasNext := nextStatus[o.Status]
		if !hasNext {
			return
		}
		o.Status = next
		o.Timeline = append(o.Timeline, TimelineEntry{
			Status: next,
			At:     now(),
			Note:   "系统自动推进",
		})
		event = OrderEvent{
			OrderID:    o.ID,
			MerchantID: o.MerchantID,
			UserID:     o.UserID,
			Status:     o.Status,
			At:         now(),
		}
		ok = true
	})
	if err != nil {
		log.Printf("simulator: update order %s: %v", orderID, err)
		return
	}
	if ok {
		sim.hub.Broadcast(event)
		log.Printf("simulator: order %s -> %s", orderID, event.Status)
	}
}
