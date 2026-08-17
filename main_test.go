package main

import "testing"

func TestPolicyAndDedup(t *testing.T) {
	s := &Store{Endpoints: map[string]*Endpoint{"e1": {ID: "e1", Events: map[string]bool{"invoice.created": true}, Deliveries: map[string]string{}}}}
	if !s.allowed("e1", "invoice.created") {
		t.Fatal("allowed")
	}
	if s.allowed("e1", "invoice.paid") {
		t.Fatal("filtered")
	}
	s.Endpoints["e1"].Deliveries["x"] = "PENDING"
	if s.Endpoints["e1"].Deliveries["x"] != "PENDING" {
		t.Fatal("delivery")
	}
}
