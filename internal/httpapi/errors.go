package httpapi

import "net/http"

type APIError struct {
	Status  int
	Message string
}

func (e APIError) Error() string { return e.Message }
func statusFor(err error) int {
	if err == nil {
		return http.StatusOK
	}
	return http.StatusBadRequest
}
func methodAllowed(w http.ResponseWriter) {
	w.Header().Set("Allow", "GET, POST")
	w.WriteHeader(http.StatusMethodNotAllowed)
}
func requestID(r *http.Request) string { return r.Header.Get("X-Request-ID") }
