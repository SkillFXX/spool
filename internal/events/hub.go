// Package events diffuse les changements d'état des morceaux vers l'interface (SSE).
package events

import "sync"

type Event struct {
	Track  int64  `json:"id"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type Hub struct {
	mu   sync.Mutex
	subs map[chan Event]struct{}
}

func New() *Hub { return &Hub{subs: map[chan Event]struct{}{}} }

// Subscribe renvoie un canal d'événements et une fonction pour se désabonner.
func (h *Hub) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, 64)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
	}
}

// Publish n'attend jamais : un client lent rate des événements plutôt que de bloquer le serveur.
func (h *Hub) Publish(e Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- e:
		default:
		}
	}
}
