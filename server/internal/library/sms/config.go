// Package sms
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/master/LICENSE
package sms

import (
	"context"
	"kadmin/internal/dao"
	"kadmin/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
)

var config *model.SmsConfig

func SetConfig(c *model.SmsConfig) {
	config = c
}

func GetConfig() *model.SmsConfig {
	return config
}

func GetModel(ctx context.Context) *gdb.Model {
	return dao.SysSmsLog.Ctx(ctx)
}
