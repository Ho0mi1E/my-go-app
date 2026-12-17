package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/cyril/simple_bank/token"
	"github.com/gin-gonic/gin"
)

const (
	authorizationHeaderKey = "authorization"
	authoriationTypeBearer = "bearer"
	authoriationPayloadKey = "authoriation_payload"
)

func authMiddlewrae(token token.Maker) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authoriztionHeader := ctx.GetHeader(authorizationHeaderKey)
		if len(authoriztionHeader) == 0 {
			err := fmt.Errorf("authoriation header is not provided")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}
		fields := strings.Fields(authoriztionHeader)
		if len(fields) < 2 {
			err := fmt.Errorf("invalid authorization header format")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}
		authorizationType := strings.ToLower(fields[0])
		if authorizationType != authoriationTypeBearer {
			err := fmt.Errorf("unsupported authorization type %s", authorizationType)
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}

		accessToken := fields[1]
		payload, err := token.VerifyToken(accessToken)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}

		ctx.Set(authoriationPayloadKey, payload)
		ctx.Next()

	}
}
