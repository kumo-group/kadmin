// Package setup
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/main/LICENSE
package setup

import "github.com/gogf/gf/v2/frame/g"

// StatusReq 查询初始化状态，无需授权
type StatusReq struct {
	g.Meta `path:"/status" method:"get" tags:"初始化" summary:"查询系统初始化状态"`
}

type StatusRes struct {
	Initialized bool `json:"initialized" dc:"是否已完成初始化"`
}

// VerifyTokenReq 验证Bootstrap UUID
type VerifyTokenReq struct {
	g.Meta `path:"/verify-token" method:"post" tags:"初始化" summary:"验证初始化凭证"`
	Token  string `json:"token" v:"required#初始化凭证不能为空" dc:"管理员输入的UUID"`
}

type VerifyTokenRes struct {
	Session string `json:"session" dc:"初始化会话凭证，后续操作需携带"`
}

// UpdateTokenReq 修改Bootstrap UUID，需要初始化会话
type UpdateTokenReq struct {
	g.Meta `path:"/token" method:"post" tags:"初始化" summary:"修改初始化凭证"`
	Session
	Token string `json:"token" v:"required#新UUID不能为空" dc:"新的UUID"`
}

type UpdateTokenRes struct{}

// Session 会话凭证载体（受保护接口嵌入使用）
type Session struct {
	Session string `json:"session" v:"required#会话凭证不能为空" dc:"初始化会话凭证"`
}

// TestConnectionReq 测试数据库连接，需要初始化会话
type TestConnectionReq struct {
	g.Meta   `path:"/test-connection" method:"post" tags:"初始化" summary:"测试数据库连接"`
	Session
	Type     string `json:"type" v:"required#数据库类型不能为空" dc:"数据库类型：mysql|pgsql"`
	Host     string `json:"host" v:"required#主机地址不能为空" dc:"数据库主机地址"`
	Port     int    `json:"port" v:"required#端口不能为空" dc:"数据库端口"`
	Username string `json:"username" v:"required#用户名不能为空" dc:"数据库用户名"`
	Password string `json:"password" dc:"数据库密码"`
	Database string `json:"database" v:"required#数据库名称不能为空" dc:"数据库名称"`
}

type TestConnectionRes struct {
	Charset string `json:"charset" dc:"服务器字符集（仅MySQL返回）"`
	Version string `json:"version" dc:"服务器版本"`
}

// InitializeReq 执行数据库初始化，需要初始化会话
type InitializeReq struct {
	g.Meta   `path:"/initialize" method:"post" tags:"初始化" summary:"执行数据库初始化"`
	Session
	Type     string `json:"type" v:"required#数据库类型不能为空" dc:"数据库类型：mysql|pgsql"`
	Host     string `json:"host" v:"required#主机地址不能为空" dc:"数据库主机地址"`
	Port     int    `json:"port" v:"required#端口不能为空" dc:"数据库端口"`
	Username string `json:"username" v:"required#用户名不能为空" dc:"数据库用户名"`
	Password string `json:"password" dc:"数据库密码"`
	Database string `json:"database" v:"required#数据库名称不能为空" dc:"数据库名称"`
}

type InitializeRes struct{}
