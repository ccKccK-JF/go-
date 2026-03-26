// 操作日志中间件
// author xiaoRui
package middleware

import (
	"admin-api/api/dao"
	"admin-api/api/entity"
	"admin-api/common/util"
	"admin-api/pkg/jwt"
	"github.com/gin-gonic/gin"
	"strings"
	"time"
)

// 操作日志中间件
func LogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := strings.ToLower(c.Request.Method)
		c.Next()
		sysAdmin, err := jwt.GetAdmin(c)
		if method != "get" && err == nil && sysAdmin != nil {
			log := entity.SysOperationLog{
				AdminId:    sysAdmin.ID,
				Username:   sysAdmin.Username,
				Method:     method,
				Ip:         c.ClientIP(),
				Url:        c.Request.URL.Path,
				CreateTime: util.HTime{Time: time.Now()},
			}
			dao.CreateSysOperationLog(log)
		}
	}
}
