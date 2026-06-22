package handler

import (
	"net/http"
	"strings"

	"github.com/aircase/auth-service/internal/authclaims"
	"github.com/gin-gonic/gin"
)

// Introspect validates a token on behalf of other services and returns its
// claims. The token may be supplied in the JSON body ({"token": "..."}) or in
// the Authorization header. This endpoint always answers 200 with an
// IntrospectResponse; an invalid token simply yields {"active": false}.
//
// @Summary      Introspect token
// @Description  Validates a JWT and returns whether it is active plus its identity claims (RFC 7662-style). Used by api-service.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      authclaims.IntrospectRequest  false  "Token to introspect (or send it as a Bearer header)"
// @Success      200   {object}  authclaims.IntrospectResponse
// @Router       /api/v1/auth/introspect [post]
func (h *AuthHandler) Introspect(c *gin.Context) {
	var req authclaims.IntrospectRequest
	_ = c.ShouldBindJSON(&req) // body is optional; header is the fallback

	token := req.Token
	if token == "" {
		token = strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
	}
	if token == "" {
		c.JSON(http.StatusOK, authclaims.IntrospectResponse{Active: false})
		return
	}

	c.JSON(http.StatusOK, h.svc.Introspect(token))
}
