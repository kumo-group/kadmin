// Package router
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/main/LICENSE
package router

import (
	"context"

	"kadmin/internal/consts"
	"kadmin/internal/controller/setup"
	"kadmin/utility/simple"

	"github.com/gogf/gf/v2/net/ghttp"
)

// Setup 初始化向导API路由
// 独立注册，不挂载到需要AdminAuth的后台路由组，仅Bootstrap模式下可用
func Setup(ctx context.Context, group *ghttp.RouterGroup) {
	group.Group(simple.RouterPrefix(ctx, consts.AppApi), func(group *ghttp.RouterGroup) {
		group.Group("/setup", func(group *ghttp.RouterGroup) {
			group.Bind(
				setup.Setup, // 初始化向导
			)
		})
	})
}
