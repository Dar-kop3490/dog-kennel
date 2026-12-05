package errors

import (
	"encoding/json"
	"net/http"
)

// Problem — RFC 7807 Problem Details
type Problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
}

func Write(w http.ResponseWriter, status int, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(Problem{
		Type:   "https://example.com/errors/" + http.StatusText(status),
		Title:  title,
		Status: status,
		Detail: detail,
	})
}

func BadRequest(w http.ResponseWriter, detail string)  { Write(w, http.StatusBadRequest, "Bad Request", detail) }
func NotFound(w http.ResponseWriter, detail string)    { Write(w, http.StatusNotFound, "Not Found", detail) }
func Conflict(w http.ResponseWriter, detail string)    { Write(w, http.StatusConflict, "Conflict", detail) }
func Internal(w http.ResponseWriter, detail string)    { Write(w, http.StatusInternalServerError, "Internal Error", detail) }
func BadGateway(w http.ResponseWriter, detail string)  { Write(w, http.StatusBadGateway, "Bad Gateway", detail) }