package auth

import (
	"encoding/json"
	"net/http"

	"github.com/soulteary/modelscope-open-world/internal/user"
)

// AuthMiddleware passes the validated user directly to the protected handler.
func AuthMiddleware(lookup func(string) (user.Info, error), next func(http.ResponseWriter, user.Info)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookies := r.Header.Get("Cookie")
		if cookies == "" {
			WriteJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
			return
		}
		info, err := lookup(cookies)
		if err != nil {
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
			return
		}
		next(w, info)
	})
}

func WriteJSON(w http.ResponseWriter, status int, data map[string]string) {
	body, _ := json.Marshal(data)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	w.Write(body)
}
