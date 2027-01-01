package main

import (
	"log"
	"net/http"
	"time"

	"github.com/soulteary/modelscope-open-world/internal/auth"
	"github.com/soulteary/modelscope-open-world/internal/user"
)

const connectPath = "/connect-to-modelscope"

func newHandler(lookup func(string) (user.Info, error)) http.Handler {
	connect := auth.AuthMiddleware(lookup, func(w http.ResponseWriter, info user.Info) {
		auth.WriteJSON(w, http.StatusOK, map[string]string{"message": "Welcome", "user": info.Name})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		defer func() {
			if err := recover(); err != nil {
				if err == http.ErrAbortHandler {
					panic(err)
				}
				log.Printf("request panic: %v", err)
				w.WriteHeader(http.StatusInternalServerError)
			}
			log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
		}()

		switch {
		case r.Method == http.MethodGet && r.URL.Path == connectPath:
			connect.ServeHTTP(w, r)
		case r.Method == http.MethodGet && r.URL.Path == connectPath+"/":
			target := *r.URL
			target.Path = connectPath
			http.Redirect(w, r, target.RequestURI(), http.StatusMovedPermanently)
		default:
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("404 page not found"))
		}
	})
}

func main() {
	log.Fatal(http.ListenAndServe(":8084", newHandler(user.GetBasicUserInfo)))
}
