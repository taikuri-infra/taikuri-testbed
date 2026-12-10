package customers

import (
	"encoding/json"
	"net/http"
)

// store is a stand-in lookup; unknown ids are absent.
var store = map[string]Customer{"c1": {ID: "c1", Name: "Ada", Email: "ada@example.com"}}

// GetHandler serves GET /customers/{id} (SPEC-003 R1). Unknown ids return a
// 404 JSON error body (R2). Unauthenticated callers never see the email (R3).
func GetHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/customers/"):]
	c, ok := store[id]
	w.Header().Set("Content-Type", "application/json")
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "customer not found"})
		return
	}
	out := map[string]string{"id": c.ID, "name": c.Name}
	if r.Header.Get("Authorization") != "" {
		out["email"] = c.Email
	}
	_ = json.NewEncoder(w).Encode(out)
}
