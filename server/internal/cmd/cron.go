// Package cmd
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/master/LICENSE
package cmd

import (
	"context"
	_ "kadmin/internal/crons"
	"kadmin/internal/bootstrap"
	"kadmin/internal/global"
	"kadmin/internal/library/cron"
	"kadmin/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gcmd"
)

var (
	Cron = &gcmd.Command{
		Name:        "cron",
		Brief:       "定时任务，用来部署一些可独立运行的定时任务，通过tcp方式和后台保持长连接通讯，动态调整任务属性。",
		Description: ``,
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			// 未完成初始化时不允许启动定时任务，任务加载依赖业务数据库
			if bootstrap.IsBootstrapMode() {
				return gerror.New("系统尚未完成初始化，无法启动定时任务服务")
			}

			// 服务日志处理
			cron.Logger().SetHandlers(global.LoggingServeLogHandler)

			// 启动定时任务
			service.SysCron().StartCron(ctx)

			// tcp客户端
			service.CronClient().Start(ctx)

			serverWg.Add(1)

			// 信号监听
			signalListen(ctx, signalHandlerForOverall)

			<-serverCloseSignal
			service.CronClient().Stop(ctx)
			cron.StopALL()
			cron.Logger().Debug(ctx, "cron successfully closed ..")
			serverWg.Done()
			return
		},
	}
)
