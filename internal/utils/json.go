// ── M1 STEP 3: A reusable WriteJSON helper ──
// WHY: Every handler will reply with JSON. Instead of repeating 2–3 lines in each one,
//      we write them once here. (C++: a free function in a utils.h/.cpp.)
// WHY: "package utils": the package name matches the folder name (internal/utils).
// WHY: Capital W in WriteJSON = exported, so cmd/main.go can call utils.WriteJSON.
// WHY: status int = the HTTP status code (200 OK, 404 Not Found, 409 Conflict...).
// WHY: data any = "any type at all" (a slice, a struct, a map). (C++: like a template parameter T.)
// WHY: ORDER MATTERS: set headers → WriteHeader(status) → write the body.
//      Once the body starts, headers and status are already sent and can't change.
// WHY: It returns error, Go's way of reporting failure (no exceptions in Go).
//      Encode returns nil on success or an error; we pass it back to the caller.
package utils

import (
	"encoding/json"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}
