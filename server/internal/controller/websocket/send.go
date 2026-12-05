// Package websocket
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/master/LICENSE
package websocket

import (
	"context"
	"kadmin/api/websocket/base"
	"kadmin/internal/websocket"
	"kadmin/utility/simple"
)

// Send 通过http发送ws消息
var Send = send{}

type send struct{}

// SendToTag 发送标签消息
func (c *send) SendToTag(ctx context.Context, req *base.SendToTagReq) (res *base.SendToTagRes, err error) {
	simple.SafeGo(ctx, func(ctx context.Context) {
		websocket.SendToTag(req.Tag, &websocket.WResponse{
			Event: req.Response.Event,
			Data:  req.Response,
		})
	})
	return
}
