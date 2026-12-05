// Package router
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/master/LICENSE
package router

import (
	"context"
	"kadmin/addons/hgexample/controller/home"
	"kadmin/addons/hgexample/global"
	"kadmin/internal/consts"
	"kadmin/internal/library/addons"

	"github.com/gogf/gf/v2/net/ghttp"
)

// Home 前台页面路由
func Home(ctx context.Context, group *ghttp.RouterGroup) {
	prefix := addons.RouterPrefix(ctx, consts.AppHome, global.GetSkeleton().Name)
	group.Group(prefix, func(group *ghttp.RouterGroup) {
		group.Bind(
			home.Index,
		)
	})
}
