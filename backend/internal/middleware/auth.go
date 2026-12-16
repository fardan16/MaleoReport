package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"maleoreport/internal/model"
	"maleoreport/internal/pkg/jwtutil"
	"maleoreport/internal/pkg/response"
)

type ctxKey string

const claimsContextKey ctxKey = "auth_claims"

func Authenticate(jwtMgr *jwtutil.Manager, onSeen ...func(context.Context, int64)) func(http.Handler) http.Handler {
	var touch func(context.Context, int64)
	if len(onSeen) > 0 {
		touch = onSeen[0]
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				response.Error(w, model.WrapError(model.ErrUnauthorized, "token authorization tidak ditemukan"))
				return
			}

			tokenStr := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
			claims, err := jwtMgr.Verify(tokenStr)
			if err != nil {
				response.Error(w, model.WrapError(model.ErrUnauthorized, "token tidak valid atau kedaluwarsa"))
				return
			}

			if touch != nil {
				go func(uid int64) {
					ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
					defer cancel()
					touch(ctx, uid)
				}(claims.UserID)
			}

			ctx := context.WithValue(r.Context(), claimsContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				response.Error(w, model.ErrUnauthorized)
				return
			}
			if _, valid := allowed[claims.Role]; !valid {
				response.Error(w, model.WrapError(model.ErrForbidden, "role tidak memiliki akses ke endpoint ini"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func ClaimsFromContext(ctx context.Context) (*jwtutil.Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(*jwtutil.Claims)
	return claims, ok
}
