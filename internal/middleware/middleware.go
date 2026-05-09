package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"quest1/internal/constant"
	"quest1/internal/util"

	"github.com/google/uuid"
)

func LoggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Log request
		wrappedWriter := &responseWriter{ResponseWriter: w}

		requestID := r.Header.Get(constant.HeaderExternalID)
		log.Printf("Request: %s %s %s %s", r.Host, r.Method, r.URL.String(), requestID)

		if requestID == "" {
			wrappedWriter.Header().Set("Content-Type", "application/json")
			wrappedWriter.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(wrappedWriter).Encode(util.BadRequest(r.Context(), fmt.Sprintf("header %s not found", constant.HeaderExternalID)))
			return
		}

		if _, err := uuid.Parse(requestID); err != nil {
			wrappedWriter.Header().Set("Content-Type", "application/json")
			wrappedWriter.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(wrappedWriter).Encode(util.BadRequest(r.Context(), fmt.Sprintf("%s not valid", constant.HeaderExternalID)))
			return
		}

		r = r.WithContext(context.WithValue(r.Context(), util.RequestID, requestID))
		// if panic recover
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Recovered from panic: %v - %s", r, requestID)
				if !wrappedWriter.wroteHeader {
					wrappedWriter.Header().Set("Content-Type", "application/json")
					wrappedWriter.WriteHeader(http.StatusInternalServerError)
					json.NewEncoder(wrappedWriter).Encode(util.InternalError(context.Background()))
				}
				return
			}
		}()
		next.ServeHTTP(wrappedWriter, r)
	})
}

func LoggingMiddlewareSSE(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log request
		wrappedWriter := &responseWriter{ResponseWriter: w}

		requestID := util.V7()

		r = r.WithContext(context.WithValue(r.Context(), util.RequestID, requestID))
		// if panic recover
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Recovered from panic: %v - %s", r, requestID)
				if !wrappedWriter.wroteHeader {
					wrappedWriter.Header().Set("Content-Type", "application/json")
					wrappedWriter.WriteHeader(http.StatusInternalServerError)
					json.NewEncoder(wrappedWriter).Encode(util.InternalError(context.Background()))
				}
				return
			}
		}()
		next.ServeHTTP(wrappedWriter, r)
	})
}

type responseWriter struct {
	http.ResponseWriter
	wroteHeader bool
}

func (rw *responseWriter) WriteHeader(code int) {
	if rw.wroteHeader {
		return
	}
	rw.wroteHeader = true
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Flush() {
	if flusher, ok := rw.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Nvx-Request-Id, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
