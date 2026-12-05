// Package common
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/master/LICENSE
package common

import (
	"kadmin/internal/model/input/sysin"

	"github.com/gogf/gf/v2/frame/g"
)

// SendTestSmsReq 发送测试短信
type SendTestSmsReq struct {
	g.Meta `path:"/sms/sendTest" tags:"短信" method:"post" summary:"发送测试短信"`
	sysin.SendCodeInp
}

type SendTestSmsRes struct {
}

// SendBindSmsReq 发送换绑短信
type SendBindSmsReq struct {
	g.Meta `path:"/sms/sendBind" tags:"短信" method:"post" summary:"发送换绑短信"`
}

type SendBindSmsRes struct {
}

// SendSmsReq 发送短信
type SendSmsReq struct {
	g.Meta `path:"/sms/send" tags:"短信" method:"post" summary:"发送短信"`
	sysin.SendCodeInp
}

type SendSmsRes struct {
}
