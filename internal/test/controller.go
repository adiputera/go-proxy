package test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// RegisterHandlers registers the dummy test endpoints to the given mux.
// These endpoints simulate a backend for self-proxy testing.
func RegisterHandlers(mux *http.ServeMux) {
	mux.HandleFunc("/test/products", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		
		// If there is a trailing slash or further path, let it pass (we handle /products/{code} below)
		// But basic ServeMux needs us to handle it
		// We can just use standard routing if we parse the path.
		// Since standard net/http in Go 1.22+ supports method and wildcards, we can use that if available.
		// Assuming Go 1.22+:
		// We'll write it assuming Go 1.22 ServeMux format.
	})

	// To make it compatible with Go 1.22 enhanced routing:
	mux.HandleFunc("GET /test/products", listProducts)
	mux.HandleFunc("GET /test/products/{code}", getProduct)
	mux.HandleFunc("GET /test/products/search", searchProducts)
	mux.HandleFunc("POST /test/auth/token", issueToken)
	mux.HandleFunc("/test/echo", echo)           // Accepts all methods
	mux.HandleFunc("/test/echo/{id}", echoWithId) // Accepts all methods
	mux.HandleFunc("GET /test/status/{code}", status)
	mux.HandleFunc("GET /test/redirect-to-products", redirectToProducts)
	mux.HandleFunc("GET /test/redirect-external", redirectExternal)
	mux.HandleFunc("GET /test/secure", secure)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func listProducts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"backend":    "self-proxy-test",
		"receivedAt": time.Now().UTC().Format(time.RFC3339),
		"products": []map[string]any{
			{"code": "P-001", "name": "Brake Pad", "price": 250000},
			{"code": "P-002", "name": "Engine Oil", "price": 120000},
			{"code": "P-003", "name": "Spark Plug", "price": 45000},
		},
	})
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	writeJSON(w, http.StatusOK, map[string]any{
		"backend":    "self-proxy-test",
		"receivedAt": time.Now().UTC().Format(time.RFC3339),
		"product": map[string]any{
			"code":  code,
			"name":  "Product " + code,
			"price": 99000,
		},
	})
}

func searchProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	writeJSON(w, http.StatusOK, map[string]any{
		"backend":    "self-proxy-test",
		"receivedAt": time.Now().UTC().Format(time.RFC3339),
		"query":      q,
		"hits": []map[string]any{
			{"code": "P-001", "name": "Brake Pad"},
			{"code": "P-002", "name": "Engine Oil"},
		},
	})
}

func issueToken(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if r.Body != nil {
		json.NewDecoder(r.Body).Decode(&body)
	}
	if body == nil {
		body = map[string]any{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"backend":      "self-proxy-test",
		"receivedAt":   time.Now().UTC().Format(time.RFC3339),
		"receivedBody": body,
		"access_token": uuid.New().String(),
		"token_type":   "Bearer",
		"expires_in":   3600,
	})
}

func echo(w http.ResponseWriter, r *http.Request) {
	buildEcho(w, r, "")
}

func echoWithId(w http.ResponseWriter, r *http.Request) {
	buildEcho(w, r, r.PathValue("id"))
}

func buildEcho(w http.ResponseWriter, r *http.Request, pathId string) {
	bodyBytes, _ := io.ReadAll(r.Body)
	bodyStr := string(bodyBytes)

	query := map[string][]string{}
	for k, v := range r.URL.Query() {
		query[k] = v
	}

	headers := map[string]string{}
	for k, v := range r.Header {
		headers[k] = strings.Join(v, ",")
	}

	resp := map[string]any{
		"backend":             "self-proxy-test",
		"receivedAt":          time.Now().UTC().Format(time.RFC3339),
		"method":              r.Method,
		"path":                r.URL.Path,
		"receivedContentType": r.Header.Get("Content-Type"),
		"receivedBody":        bodyStr,
		"query":               query,
		"headers":             headers,
	}

	if pathId != "" {
		resp["pathId"] = pathId
	}

	writeJSON(w, http.StatusOK, resp)
}

func status(w http.ResponseWriter, r *http.Request) {
	codeStr := r.PathValue("code")
	code, err := strconv.Atoi(codeStr)
	if err != nil || code < 100 || code > 599 {
		code = 200
	}

	writeJSON(w, code, map[string]any{
		"backend": "self-proxy-test",
		"status":  code,
	})
}

func redirectToProducts(w http.ResponseWriter, r *http.Request) {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	host := r.Host
	if host == "" {
		host = "localhost"
	}
	absolute := fmt.Sprintf("%s://%s/test/products", scheme, host)
	w.Header().Set("Location", absolute)
	w.WriteHeader(http.StatusFound)
}

func redirectExternal(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Location", "https://login.google.com/oauth")
	w.WriteHeader(http.StatusFound)
}

func secure(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"backend": "self-proxy-test",
			"error":   "missing Authorization header",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"backend":       "self-proxy-test",
		"authorization": auth,
		"message":       "access granted",
	})
}
