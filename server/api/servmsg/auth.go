// Package servmsg
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/master/LICENSE
package servmsg

import (
	"kadmin/internal/library/network/tcp"
	"kadmin/internal/model/input/servmsgin"
)

// AuthSummaryReq 授权信息
type AuthSummaryReq struct {
}

// AuthSummaryRes 响应授权信息
type AuthSummaryRes struct {
	tcp.ServerRes
	Data *servmsgin.AuthSummaryModel `json:"data,omitempty" description:"数据集"`
}
