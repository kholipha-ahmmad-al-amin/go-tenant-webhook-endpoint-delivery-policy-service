package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sync"
)

type Endpoint struct {
	ID         string
	Tenant     string
	URL        string
	Events     map[string]bool
	Deliveries map[string]string
}
type Store struct {
	sync.RWMutex
	Endpoints map[string]*Endpoint
}

func (s *Store) allowed(id, event string) bool {
	s.RLock()
	defer s.RUnlock()
	e := s.Endpoints[id]
	return e != nil && e.Events[event]
}
func main() {
	s := &Store{Endpoints: map[string]*Endpoint{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"status": "ok", "lan_ready": true})
	})
	mux.HandleFunc("/api/endpoints", func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			ID, Tenant, URL string
			Events          []string
		}
		if json.NewDecoder(r.Body).Decode(&p) != nil || p.ID == "" || p.Tenant == "" {
			http.Error(w, "id tenant required", 400)
			return
		}
		if _, e := url.ParseRequestURI(p.URL); e != nil {
			http.Error(w, "invalid url", 400)
			return
		}
		ev := map[string]bool{}
		for _, x := range p.Events {
			ev[x] = true
		}
		s.Lock()
		s.Endpoints[p.ID] = &Endpoint{ID: p.ID, Tenant: p.Tenant, URL: p.URL, Events: ev, Deliveries: map[string]string{}}
		s.Unlock()
		json.NewEncoder(w).Encode(s.Endpoints[p.ID])
	})
	mux.HandleFunc("/api/deliveries", func(w http.ResponseWriter, r *http.Request) {
		var p struct{ Endpoint, EventID, EventType string }
		json.NewDecoder(r.Body).Decode(&p)
		s.Lock()
		defer s.Unlock()
		e := s.Endpoints[p.Endpoint]
		if e == nil || !e.Events[p.EventType] {
			http.Error(w, "delivery not allowed", 403)
			return
		}
		if _, ok := e.Deliveries[p.EventID]; ok {
			json.NewEncoder(w).Encode(map[string]bool{"duplicate": true})
			return
		}
		e.Deliveries[p.EventID] = "PENDING"
		json.NewEncoder(w).Encode(map[string]string{"status": "PENDING"})
	})
	http.ListenAndServe("0.0.0.0:8810", mux)
}
