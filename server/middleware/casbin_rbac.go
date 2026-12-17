// Adapted from GVA v2.8.8 for Orihub
package middleware

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"strconv"
	"strings"
)

// CasbinHandler 拦截器
func CasbinHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		authority := c.GetInt("authority")
		//获取请求的PATH
		path := c.Request.URL.Path
		obj := strings.TrimPrefix(path, "/api")
		// 获取请求方法
		act := c.Request.Method
		// 获取用户的角色
		sub := strconv.Itoa(authority)
		e := utils.GetCasbin() // 判断策略中是否存在
		success, _ := e.Enforce(sub, obj, act)
		if !success {
			c.JSON(403, response.Response{Code: 403, Msg: "权限不足"})
			c.Abort()
			return
		}
		c.Next()
	}
}
