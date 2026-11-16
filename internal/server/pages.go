package server

import (
	"encoding/json"
	"net/http"
)

// writeJSONBody encodes v as the response body. The caller owns the status
// code and the content type.
func writeJSONBody(w http.ResponseWriter, v any) error {
	return json.NewEncoder(w).Encode(v)
}
