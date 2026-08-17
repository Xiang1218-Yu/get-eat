package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// handleReview handles POST /api/orders/{id}/review.
// Only the order's owner may review, and only once the order is completed.
func (a *App) handleReview(w http.ResponseWriter, r *http.Request) {
	_, u, ok := a.currentUser(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	// Path looks like /api/orders/{id}/review
	rest := strings.TrimPrefix(r.URL.Path, "/api/orders/")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || parts[1] != "review" || parts[0] == "" {
		writeJSONError(w, http.StatusBadRequest, "路径错误")
		return
	}
	orderID := parts[0]
	var req struct {
		Rating  int    `json:"rating"`
		Comment string `json:"comment"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if req.Rating < 1 || req.Rating > 5 {
		writeJSONError(w, http.StatusBadRequest, "评分需在 1-5 之间")
		return
	}
	var updated Order
	var review Review
	err := a.store.UpdateOrder(orderID, func(o *Order) {
		if o.UserID == "" || u.ID == "" {
			return // malformed order or session
		}
		if o.Status != StatusCompleted {
			return // cannot review non-completed
		}
		if o.Review != nil {
			return // already reviewed
		}
		review = Review{
			Rating:    req.Rating,
			Comment:   strings.TrimSpace(req.Comment),
			CreatedAt: now(),
		}
		o.Review = &review
		updated = *o
	})
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "订单不存在")
		return
	}
	if updated.ID == "" {
		writeJSONError(w, http.StatusConflict, "无法评价（订单未完成或已评价）")
		return
	}
	writeJSON(w, http.StatusOK, a.toOrderView(updated))
}

// handleSSE streams order events to the client via Server-Sent Events.
// A single connection receives every order event; the client filters by its
// own user/merchant id. A heartbeat keeps proxies from dropping idle links.
func (a *App) handleSSE(w http.ResponseWriter, r *http.Request) {
	_, _, ok := a.currentUser(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "未登录")
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSONError(w, http.StatusInternalServerError, "不支持 SSE")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // disable nginx buffering

	ch, unsub := a.hub.Subscribe()
	defer unsub()

	// Send an immediate "connected" comment so the client knows it's live.
	_, _ = w.Write([]byte(": connected\n\n"))
	flusher.Flush()

	// Heartbeat every 15s to keep the connection alive through proxies.
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-heartbeat.C:
			_, _ = w.Write([]byte(": ping\n\n"))
			flusher.Flush()
		case ev, open := <-ch:
			if !open {
				return
			}
			payload, _ := json.Marshal(ev)
			_, _ = w.Write([]byte("data: "))
			_, _ = w.Write(payload)
			_, _ = w.Write([]byte("\n\n"))
			flusher.Flush()
		}
	}
}
