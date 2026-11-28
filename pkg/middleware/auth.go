package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/roomos/api/pkg/apperror"
	"github.com/roomos/api/pkg/response"
)

const ClaimsKey = "claims"

type Claims struct {
	AccountID string `json:"account_id"`
	Role      string `json:"role"`
	jwt.RegisteredClaims
}

func Auth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			response.Error(c, apperror.New(apperror.ErrUnauthorized, "Thiếu token xác thực"))
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims := &Claims{}

		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			response.Error(c, apperror.New(apperror.ErrUnauthorized, "Token không hợp lệ hoặc đã hết hạn"))
			c.Abort()
			return
		}

		c.Set(ClaimsKey, claims)
		c.Next()
	}
}

func OptionalAuth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.Next()
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims := &Claims{}

		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(jwtSecret), nil
		})

		if err == nil && token.Valid {
			c.Set(ClaimsKey, claims)
		}
		c.Next()
	}
}

func GetClaims(c *gin.Context) (*Claims, bool) {
	val, exists := c.Get(ClaimsKey)
	if !exists {
		return nil, false
	}
	claims, ok := val.(*Claims)
	return claims, ok
}

type ctxKey string

const claimsCtxKey ctxKey = "claims"

// InjectClaimsToCtx đẩy JWT claims từ Gin context vào standard context.Context.
// Mount middleware này trên route GraphQL để resolver đọc được qua GetClaimsFromCtx.
func InjectClaimsToCtx() gin.HandlerFunc {
	return func(c *gin.Context) {
		if claims, ok := GetClaims(c); ok {
			ctx := context.WithValue(c.Request.Context(), claimsCtxKey, claims)
			c.Request = c.Request.WithContext(ctx)
		}
		c.Next()
	}
}

// GetClaimsFromCtx lấy Claims từ standard context.Context — dùng trong gqlgen resolvers.
func GetClaimsFromCtx(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(claimsCtxKey).(*Claims)
	return claims, ok
}

func RequireRole(roles ...string) gin.HandlerFunc {
	roleSet := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		roleSet[r] = struct{}{}
	}

	return func(c *gin.Context) {
		claims, ok := GetClaims(c)
		if !ok {
			response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
			c.Abort()
			return
		}
		if _, allowed := roleSet[claims.Role]; !allowed {
			response.Error(c, apperror.New(apperror.ErrForbidden, "Không có quyền thực hiện thao tác này"))
			c.Abort()
			return
		}
		c.Next()
	}
}
