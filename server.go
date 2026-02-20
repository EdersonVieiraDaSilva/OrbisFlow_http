package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// gzipResponseWriter intercepta a resposta para comprimir os dados
type gzipResponseWriter struct {
	io.Writer
	http.ResponseWriter
}

func (w gzipResponseWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}

// StartServer gerencia o serviço HTTP
func StartServer() {
	port := ":8080"
	staticDir := "./www" // Sua pasta com o site

	fs := http.FileServer(http.Dir(staticDir))

	// Handler com Gzip e Segurança
	http.HandleFunc("/", BasicAuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		// Log de acesso para o Monitor
		newSession := ClientSession{
			IP:        r.RemoteAddr,
			Path:      r.URL.Path,
			Timestamp: time.Now().Format("15:04:05"),
		}
		ActiveClients = append(ActiveClients, newSession)
		LogToFile(fmt.Sprintf("HTTP_GET: %s | %s", r.RemoteAddr, r.URL.Path))

		// Verifica se o navegador suporta Gzip
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			fs.ServeHTTP(w, r)
			return
		}

		// Configura Compressão Gzip
		w.Header().Set("Content-Encoding", "gzip")
		gz := gzip.NewWriter(w)
		defer gz.Close()

		fs.ServeHTTP(gzipResponseWriter{Writer: gz, ResponseWriter: w}, r)
	}))

	fmt.Printf("OrbisFlow HTTP -> Porta %s | Servindo: %s\n", port, staticDir)
	if err := http.ListenAndServe(port, nil); err != nil {
		fmt.Println("Erro Fatal no Servidor:", err)
	}
}
