// Package genrouter
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2025 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/master/LICENSE
// @AutoGenerate Version 2.17.8
package genrouter

import "kadmin/internal/controller/admin/sys"

func init() {
	LoginRequiredRouter = append(LoginRequiredRouter, sys.OptionTreeDemo) // 选项树表
}
