// Package index
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/master/LICENSE
package index

import (
	"kadmin/addons/hgexample/model/input/sysin"

	"github.com/gogf/gf/v2/frame/g"
)

// TestReq 测试
type TestReq struct {
	g.Meta `path:"/index/test" method:"get" tags:"功能案例" summary:"测试首页"`
	sysin.IndexTestInp
}

type TestRes struct {
	g.Meta `mime:"text/html" type:"string" example:"<html/>"`
}
