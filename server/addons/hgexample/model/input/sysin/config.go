// Package sysin
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/master/LICENSE
package sysin

import (
	"kadmin/internal/model/input/sysin"

	"github.com/gogf/gf/v2/frame/g"
)

// UpdateConfigInp 更新指定配置
type UpdateConfigInp struct {
	sysin.UpdateAddonsConfigInp
}

type GetConfigInp struct {
	sysin.GetAddonsConfigInp
}

type GetConfigModel struct {
	List g.Map `json:"list"`
}
