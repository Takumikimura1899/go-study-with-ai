package middleware

import "net/http"

// Middleware はHTTPミドルウェアの型定義です。
type Middleware func(http.Handler) http.Handler

// Chain は複数のミドルウェアを連結します。
// ミドルウェアは引数の順番で適用されます（最初が最外側）。
//
// 例:
//
//	Chain(Logging, Recovery, CORS)(handler)
//
// これは以下と同等です:
//
//	Logging(Recovery(CORS(handler)))
func Chain(middlewares ...Middleware) Middleware {
	return func(final http.Handler) http.Handler {
		// 逆順でラップ（最後のミドルウェアが最も内側になる）
		for i := len(middlewares) - 1; i >= 0; i-- {
			final = middlewares[i](final)
		}
		return final
	}
}
