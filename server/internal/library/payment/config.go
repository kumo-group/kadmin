// Package payment
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/master/LICENSE
package payment

import "kadmin/internal/model"

var config *model.PayConfig

func SetConfig(c *model.PayConfig) {
	config = c
}

func GetConfig() *model.PayConfig {
	return config
}
