// Package setup
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/main/LICENSE
package setup

import (
	"context"

	"kadmin/api/setup"
	"kadmin/internal/bootstrap"
	"kadmin/internal/bootstrap/database"

	"github.com/gogf/gf/v2/errors/gerror"
)

var Setup = cSetup{}

type cSetup struct{}

// requireBootstrap 未初始化状态守卫：已初始化后拒绝所有首次初始化操作
func requireBootstrap() error {
	if !bootstrap.IsBootstrapMode() {
		return gerror.New("系统已完成初始化，初始化接口已关闭")
	}
	return nil
}

// Status 查询系统初始化状态，无需授权
func (c *cSetup) Status(ctx context.Context, req *setup.StatusReq) (res *setup.StatusRes, err error) {
	st, err := bootstrap.LoadState()
	if err != nil {
		return nil, gerror.New("系统初始化状态异常")
	}
	return &setup.StatusRes{Initialized: st.Initialized}, nil
}

// VerifyToken 验证Bootstrap UUID，成功后建立初始化会话
func (c *cSetup) VerifyToken(ctx context.Context, req *setup.VerifyTokenReq) (res *setup.VerifyTokenRes, err error) {
	if err = requireBootstrap(); err != nil {
		return
	}

	sessionID, err := bootstrap.VerifyTokenWithSession(ctx, req.Token)
	if err != nil {
		return
	}
	return &setup.VerifyTokenRes{Session: sessionID}, nil
}

// UpdateToken 修改Bootstrap UUID，需要有效初始化会话
func (c *cSetup) UpdateToken(ctx context.Context, req *setup.UpdateTokenReq) (res *setup.UpdateTokenRes, err error) {
	if err = requireBootstrap(); err != nil {
		return
	}

	// 修改UUID前需先验证旧凭证建立会话
	if !bootstrap.VerifySession(req.Session.Session) {
		return nil, gerror.New("初始化会话无效或已过期，请重新验证凭证")
	}

	if err = bootstrap.UpdateToken(ctx, req.Token); err != nil {
		return
	}
	return &setup.UpdateTokenRes{}, nil
}

// TestConnection 测试数据库连接，需要有效初始化会话
func (c *cSetup) TestConnection(ctx context.Context, req *setup.TestConnectionReq) (res *setup.TestConnectionRes, err error) {
	if err = requireBootstrap(); err != nil {
		return
	}
	if !bootstrap.VerifySession(req.Session.Session) {
		return nil, gerror.New("初始化会话无效或已过期，请重新验证凭证")
	}

	in := &database.ConnInput{
		Type:     req.Type,
		Host:     req.Host,
		Port:     req.Port,
		Username: req.Username,
		Password: req.Password,
		Database: req.Database,
	}
	if err = database.FilterInput(in); err != nil {
		return
	}

	result, err := database.TestConnection(ctx, in)
	if err != nil {
		return
	}
	return &setup.TestConnectionRes{
		Charset: result.Charset,
		Version: result.Version,
	}, nil
}

// Initialize 执行数据库初始化（P4实现），需要有效初始化会话
func (c *cSetup) Initialize(ctx context.Context, req *setup.InitializeReq) (res *setup.InitializeRes, err error) {
	if err = requireBootstrap(); err != nil {
		return
	}
	if !bootstrap.VerifySession(req.Session.Session) {
		return nil, gerror.New("初始化会话无效或已过期，请重新验证凭证")
	}

	return nil, gerror.New("数据库初始化功能尚未开放，请等待后续版本")
}
