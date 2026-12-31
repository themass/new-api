package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"

	"github.com/gin-gonic/gin"
)

const fulfillmentSecretHeader = "X-Fulfillment-Secret"

func FulfillmentAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.FulfillmentEnabled() {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"message": "fulfillment disabled",
				"code":    "disabled",
			})
			return
		}
		got := strings.TrimSpace(c.GetHeader(fulfillmentSecretHeader))
		want := common.FulfillmentSecret
		if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "unauthorized",
				"code":    "unauthorized",
			})
			return
		}
		c.Next()
	}
}