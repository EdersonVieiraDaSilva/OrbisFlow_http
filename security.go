package main

import "net/http"

func BasicAuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()

		// Credenciais OrbisFlow HTTP
		const adminUser = "admin"
		const adminPass = "alemanha@99"

		if !ok || user != adminUser || pass != adminPass {
			w.Header().Set("WWW-Authenticate", `Basic realm="OrbisFlow HTTP"`)
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Acesso restrito ao servidor OrbisFlow HTTP."))
			return
		}
		next(w, r)
	}
}
