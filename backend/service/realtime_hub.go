package service

import (
	"encoding/json"
	"strings"
	"sync"
	"time"
)

type RealtimeMessage struct {
	Event      string      `json:"event"`
	Module     string      `json:"module"`
	Action     string      `json:"action"`
	InstansiID int64       `json:"instansi_id"`
	RecordID   interface{} `json:"record_id,omitempty"`
	Payload    interface{} `json:"payload,omitempty"`
	Timestamp  time.Time   `json:"timestamp"`
	SentAt     time.Time   `json:"sent_at"`
}

type RealtimeSubscription struct {
	C          chan string
	instansiID int64
	superAdmin bool
}

type EventHub struct {
	mu      sync.RWMutex
	clients map[*RealtimeSubscription]struct{}
}

func NewEventHub() *EventHub {
	return &EventHub{clients: make(map[*RealtimeSubscription]struct{})}
}

func (h *EventHub) Count() int {
	if h == nil {
		return 0
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

func (h *EventHub) Subscribe(instansiID int64, superAdmin bool) *RealtimeSubscription {
	if h == nil {
		return nil
	}
	sub := &RealtimeSubscription{
		C:          make(chan string, 64),
		instansiID: instansiID,
		superAdmin: superAdmin,
	}
	h.mu.Lock()
	h.clients[sub] = struct{}{}
	h.mu.Unlock()
	return sub
}

func (h *EventHub) Unsubscribe(sub *RealtimeSubscription) {
	if h == nil || sub == nil {
		return
	}
	h.mu.Lock()
	if _, ok := h.clients[sub]; ok {
		delete(h.clients, sub)
		close(sub.C)
	}
	h.mu.Unlock()
}

func splitEvent(event string) (string, string) {
	event = strings.TrimSpace(event)
	if event == "" {
		return "app", "updated"
	}
	parts := strings.SplitN(event, ".", 2)
	module := normalizeRealtimeModule(parts[0])
	action := "updated"
	if len(parts) > 1 && strings.TrimSpace(parts[1]) != "" {
		action = strings.TrimSpace(parts[1])
	}
	return module, action
}

func normalizeRealtimeModule(module string) string {
	switch strings.Trim(strings.ToLower(module), "/ ") {
	case "contact", "contacts":
		return "contacts"
	case "reminder", "reminders":
		return "reminder"
	case "template_message", "template-messages", "template-message":
		return "template_message"
	case "jenis_aplikasi", "jenis-aplikasi":
		return "jenis_aplikasi"
	case "jenis_template", "jenis-template":
		return "jenis_template"
	case "delivery-log", "delivery-logs", "notification_delivery_logs":
		return "delivery_log"
	case "audit-logs", "audit_log", "audit_logs":
		return "audit_log"
	case "settings", "setting":
		return "settings"
	case "subscription", "subscriptions":
		return "subscription"
	case "payments", "payment":
		return "payment"
	case "roles", "role":
		return "role"
	case "permissions", "permission":
		return "permission"
	default:
		if module == "" {
			return "app"
		}
		return strings.ReplaceAll(strings.Trim(module, "/ "), "-", "_")
	}
}

func (h *EventHub) Broadcast(instansiID int64, event string, payload interface{}) {
	if h == nil {
		return
	}
	module, action := splitEvent(event)
	canonicalEvent := module + "." + action
	now := time.Now()
	var recordID interface{}
	if payloadMap, ok := payload.(map[string]interface{}); ok {
		recordID = payloadMap["record_id"]
	}
	msg, err := json.Marshal(RealtimeMessage{
		Event:      canonicalEvent,
		Module:     module,
		Action:     action,
		InstansiID: instansiID,
		RecordID:   recordID,
		Payload:    payload,
		Timestamp:  now,
		SentAt:     now,
	})
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for sub := range h.clients {
		// instansiID 0 = broadcast global untuk perubahan konfigurasi/role/instansi
		// yang perlu diterima semua pengguna aktif. Selain itu event tetap scoped tenant.
		if instansiID != 0 && !sub.superAdmin && sub.instansiID != instansiID {
			continue
		}
		select {
		case sub.C <- string(msg):
		default:
			// Drop event jika client lambat agar worker dan request utama tidak tersendat.
		}
	}
}
