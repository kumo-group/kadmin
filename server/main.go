// Package main
// @Link  https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License  https://github.com/kumo-group/kadmin/blob/main/LICENSE
package main

import (
	_ "kadmin/internal/packed"

	_ "kadmin/addons/modules"
	"kadmin/internal/bootstrap"
	"kadmin/internal/cmd"
	"kadmin/internal/global"
	_ "kadmin/internal/logic"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/os/gctx"
)

func main() {
	var ctx = gctx.GetInitCtx()

	// 基础启动（不依赖业务数据库），并根据Bootstrap状态标记当前运行模式
	global.InitBase(ctx)

	// 业务启动仅已在初始化完成的Normal模式下执行；Bootstrap模式只启动初始化所需的HTTP服务
	if !bootstrap.IsBootstrapMode() {
		global.InitBusiness(ctx)
	}

	cmd.Main.Run(ctx)
}
