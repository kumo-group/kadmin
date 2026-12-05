// Package bootstrap
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/main/LICENSE
package bootstrap

import (
	"context"
	"sync/atomic"

	"github.com/gogf/gf/v2/frame/g"
)

// 运行模式
const (
	ModeBootstrap int32 = 1 // Bootstrap 模式：系统未完成初始化，仅提供初始化所需的HTTP服务
	ModeNormal    int32 = 2 // Normal 模式：已初始化，执行现有完整业务启动流程
)

var (
	mode atomic.Int32
)

// Init Bootstrap 状态初始化，在基础启动阶段调用
// 根据持久化状态决定当前进程的运行模式：
//   - 未初始化：进入 Bootstrap 模式
//   - 已初始化：进入 Normal 模式
//   - 状态文件损坏：直接 Fatal，防止对已初始化的数据库重复执行初始化
func Init(ctx context.Context) {
	st, err := LoadState()
	if err != nil {
		g.Log().Fatal(ctx, err)
	}

	if st.Initialized {
		mode.Store(ModeNormal)
		return
	}

	mode.Store(ModeBootstrap)

	// 未初始化启动时生成新的UUID并写入token文件，作为本次启动的初始化凭证
	// 写入失败时返回错误，调用方应中止启动，不能开放无凭证的初始化入口
	if err := EnsureToken(ctx); err != nil {
		g.Log().Fatalf(ctx, "bootstrap token write fail:%+v", err)
	}
}

// IsBootstrapMode 当前进程是否处于 Bootstrap 模式
func IsBootstrapMode() bool {
	return mode.Load() == ModeBootstrap
}

// IsNormalMode 当前进程是否处于 Normal 模式
func IsNormalMode() bool {
	return mode.Load() == ModeNormal
}

// SetNormal 初始化完成后切换为 Normal 模式（P5 使用）
func SetNormal() {
	mode.Store(ModeNormal)
}
