package httputil

import (
    "encoding/json"
    "errors"
    "log"
    "net/http"
)

func WriteJSON(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)

    if err := json.NewEncoder(w).Encode(data); err != nil {
        log.Printf("Write JSON response: %v", err)
    }
}

func WriteInvalidBody(w http.ResponseWriter, err error) {
    var limitErr *http.MaxBytesError

    if errors.As(err, &limitErr) {
        WriteJSON(w, http.StatusRequestEntityTooLarge, map[string]string{
            "error": "Request body is too large",
        })
        return
    }

    WriteJSON(w, http.StatusBadRequest, map[string]string{
        "error": "Request body contains invalid JSON or unexpected fields",
    })
}

func WriteInvalidCredentials(w http.ResponseWriter) {
    WriteJSON(w, http.StatusUnauthorized, map[string]string{
        "error": "Invalid username or password",
    })
}

func WriteUnauthorized(w http.ResponseWriter) {
    WriteJSON(w, http.StatusUnauthorized, map[string]string{
        "error": "Authentication required",
    })
}