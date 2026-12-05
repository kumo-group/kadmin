// Package bootstrap
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/main/LICENSE
package bootstrap

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// 会话默认参数（阈值由实现阶段确定，记录于测试报告）
const (
	sessionTTL        = 30 * time.Minute // 会话有效期，超时需重新验证UUID
	verifyMaxAttempts = 10               // 连续验证失败锁定阈值
	verifyLockWindow  = 10 * time.Minute // 验证失败锁定窗口
	verifyLimitWindow = 1 * time.Minute  // 验证频率统计窗口
	verifyLimitMax    = 20               // 单窗口内允许的最大验证请求次数
)

// Session 初始化授权会话
// 绑定当前进程，服务重启后自动失效（内存态，不做持久化）
type Session struct {
	id        string    // 会话凭证
	createdAt time.Time
	lastUsed  time.Time
}

var (
	sessionMu     sync.Mutex
	activeSession *Session // 单会话设计：同一时刻仅允许一个有效初始化会话

	verifyFailCount    int       // 连续验证失败次数
	verifyFailSince    time.Time // 当前失败统计起点
	verifyLockedUntil  time.Time // 验证锁定截止时间
	verifyWindowStart  time.Time // 频率限制当前窗口起点
	verifyWindowReqs   int       // 当前窗口内请求计数
	verifyLimitedUntil time.Time // 频率限制截止时间
)

// GenerateSessionID 生成会话凭证（随机token，非UUID）
func GenerateSessionID() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return hex.EncodeToString(buf)
}

// CreateSession UUID验证成功后建立初始化会话，返回会话凭证
// 新会话建立时使旧会话失效（单会话）
func CreateSession() string {
	sessionMu.Lock()
	defer sessionMu.Unlock()

	now := time.Now()
	activeSession = &Session{
		id:        GenerateSessionID(),
		createdAt: now,
		lastUsed:  now,
	}
	return activeSession.id
}

// VerifySession 校验初始化会话有效性
// 有效则刷新活跃时间并返回true；会话不存在、过期或已初始化完成均返回false
func VerifySession(id string) bool {
	sessionMu.Lock()
	defer sessionMu.Unlock()

	if activeSession == nil || id == "" {
		return false
	}

	if activeSession.id != id {
		return false
	}

	if time.Since(activeSession.lastUsed) > sessionTTL {
		activeSession = nil
		return false
	}

	activeSession.lastUsed = time.Now()
	return true
}

// DestroySession 销毁初始化会话（初始化完成或修改UUID后调用）
func DestroySession() {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	activeSession = nil
}

// allowVerifyRequest 验证频率限制与失败锁定检查
func allowVerifyRequest() error {
	now := time.Now()

	// 连续失败锁定
	if verifyLockedUntil.After(now) {
		return gerror.Newf("验证失败次数过多，请 %v 后重试", gtime.New(verifyLockedUntil.Unix()).Format("Y-m-d H:i:s"))
	}

	// 频率限制
	if verifyWindowStart.IsZero() || now.Sub(verifyWindowStart) > verifyLimitWindow {
		verifyWindowStart = now
		verifyWindowReqs = 0
	}
	verifyWindowReqs++
	if verifyWindowReqs > verifyLimitMax {
		return gerror.New("验证请求过于频繁，请稍后重试")
	}
	return nil
}

// recordVerifyResult 记录验证结果（成功清零，失败累计并在达到阈值时锁定）
func recordVerifyResult(success bool) {
	if success {
		verifyFailCount = 0
		verifyFailSince = time.Time{}
		return
	}

	now := time.Now()
	if verifyFailSince.IsZero() || now.Sub(verifyFailSince) > verifyLockWindow {
		verifyFailSince = now
		verifyFailCount = 0
	}
	verifyFailCount++
	if verifyFailCount >= verifyMaxAttempts {
		verifyLockedUntil = now.Add(verifyLockWindow)
		verifyFailCount = 0
	}
}

// VerifyTokenWithSession 验证UUID并建立初始化会话
// 统一入口：频率限制→锁定检查→凭证比较→会话建立
// 无论成功失败都不记录UUID内容，不泄露具体失败原因
func VerifyTokenWithSession(ctx context.Context, in string) (sessionID string, err error) {
	if err = allowVerifyRequest(); err != nil {
		recordVerifyResult(false)
		return
	}

	if err = VerifyToken(in); err != nil {
		recordVerifyResult(false)
		return
	}

	recordVerifyResult(true)
	sessionID = CreateSession()
	g.Log().Info(ctx, "bootstrap token verified, session created.")
	return
}

// MarkInitialized 标记系统已完成初始化
// 持久化状态与UUID，销毁初始化会话，切换运行模式（P5使用）
func MarkInitialized(ctx context.Context, token string) error {
	tokenMu.Lock()
	defer tokenMu.Unlock()

	if err := SaveState(&State{Initialized: true, Token: token}); err != nil {
		return err
	}

	DestroySession()
	SetNormal()
	g.Log().Info(ctx, "bootstrap initialized complete.")
	return nil
}
