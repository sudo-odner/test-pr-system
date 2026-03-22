package middleware

import (
	"net/http"
	"time"

	"go.uber.org/zap"
)

type WarpWriteHeader struct {
	http.ResponseWriter
	statusCode int
}

func (r *WarpWriteHeader) WriteHeader(status int) {
	r.statusCode = status
	r.ResponseWriter.WriteHeader(status)
}

func LoggerMiddleware(log *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := &WarpWriteHeader{
				ResponseWriter: w,
				statusCode:     r.ProtoMajor,
			}

			next.ServeHTTP(ww, r)
			log.Info("HTTP",
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
				zap.String("addr", r.RemoteAddr),
				zap.Int("stauts", ww.statusCode),
				zap.Duration("duraction", time.Since(start)),
			)
		})
	}
}
