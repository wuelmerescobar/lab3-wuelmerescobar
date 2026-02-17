package utils

import (
	"encoding/json"
	"net/http"
)

// WriteJSON writes any Go value as JSON
func WriteJSON(w http.ResponseWriter, status int, data any) error {
	jsResponse, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(jsResponse)
	return err
}

// ReadJSON reads JSON from request body into dst (pointer to struct/map).
func ReadJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
