// Package router
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/master/LICENSE
package router

import (
	"context"
	"kadmin/internal/consts"
	apicommon "kadmin/internal/controller/api/common"
	"kadmin/internal/controller/api/member"
	"kadmin/internal/controller/api/pay"
	"kadmin/internal/service"
	"kadmin/utility/simple"

	"github.com/gogf/gf/v2/net/ghttp"
)

// Api 前台路由
func Api(ctx context.Context, group *ghttp.RouterGroup) {
	group.Bind(
		apicommon.Site, // 健康检查，路径 /health
	)
	group.Group(simple.RouterPrefix(ctx, consts.AppApi), func(group *ghttp.RouterGroup) {
		group.Bind(
			pay.NewV1(), // 支付异步通知
		)
		group.Middleware(service.Middleware().ApiAuth)
		group.Bind(
			member.NewV1(), // 管理员
		)
	})
}
