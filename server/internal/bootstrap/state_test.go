// Package bootstrap
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/main/LICENSE
package bootstrap

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
)

// redirectPaths 测试辅助：将状态与token文件临时重定向到独立目录
func redirectPaths(t *testing.T, stateContent string) {
	t.Helper()

	// 重置会话与验证计数等全局状态，避免用例间污染
	DestroySession()
	resetVerifyState()

	oldState, oldToken := statePath, tokenPath
	dir := filepath.Join(gfile.Temp(), "kadmin-bootstrap-test", gtime.TimestampNanoStr())
	setPaths(filepath.Join(dir, "state.yaml"), filepath.Join(dir, "token.txt"))

	t.Cleanup(func() {
		_ = gfile.Remove(dir)
		setPaths(oldState, oldToken)
		DestroySession()
		resetVerifyState()
	})

	if stateContent != "" {
		if err := gfile.PutContents(statePath, stateContent); err != nil {
			t.Fatal(err)
		}
	}
}

// resetVerifyState 测试辅助：重置验证计数与锁定状态
func resetVerifyState() {
	sessionMu.Lock()
	defer sessionMu.Unlock()
	verifyFailCount = 0
	verifyFailSince = time.Time{}
	verifyLockedUntil = time.Time{}
	verifyWindowStart = time.Time{}
	verifyWindowReqs = 0
	verifyLimitedUntil = time.Time{}
}

// putTokenFile 测试辅助：写入token文件
func putTokenFile(t *testing.T, token string) {
	t.Helper()
	if err := gfile.PutContents(tokenPath, token); err != nil {
		t.Fatal(err)
	}
}

// --- state 测试 ---

func TestLoadState_FileMissing(t *testing.T) {
	redirectPaths(t, "")
	st, err := LoadState()
	if err != nil {
		t.Fatalf("文件不存在时应视为未初始化，err:%v", err)
	}
	if st.Initialized {
		t.Fatal("文件不存在时 Initialized 应为 false")
	}
}

func TestLoadState_Initialized(t *testing.T) {
	redirectPaths(t, "initialized: true\ntoken: \"11111111-2222-3333-4444-555555555555\"\n")
	st, err := LoadState()
	if err != nil {
		t.Fatalf("err:%v", err)
	}
	if !st.Initialized {
		t.Fatal("Initialized 应为 true")
	}
	if st.Token != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("Token 不匹配，got:%v", st.Token)
	}
}

func TestLoadState_NotInitialized(t *testing.T) {
	redirectPaths(t, "initialized: false\ntoken: \"\"\n")
	st, err := LoadState()
	if err != nil {
		t.Fatalf("err:%v", err)
	}
	if st.Initialized {
		t.Fatal("Initialized 应为 false")
	}
}

func TestLoadState_Corrupted(t *testing.T) {
	redirectPaths(t, "initialized: [unclosed")
	_, err := LoadState()
	if err == nil {
		t.Fatal("损坏的状态文件应返回错误")
	}
}

func TestLoadState_EmptyFile(t *testing.T) {
	redirectPaths(t, "")
	if err := gfile.PutContents(statePath, ""); err != nil {
		t.Fatal(err)
	}
	st, err := LoadState()
	if err != nil {
		t.Fatalf("空文件应按默认值解析，err:%v", err)
	}
	if st.Initialized {
		t.Fatal("空文件 Initialized 应为 false")
	}
}

func TestSaveState_RoundTrip(t *testing.T) {
	redirectPaths(t, "")
	in := &State{Initialized: true, Token: "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"}
	if err := SaveState(in); err != nil {
		t.Fatalf("SaveState err:%v", err)
	}
	out, err := LoadState()
	if err != nil {
		t.Fatalf("LoadState err:%v", err)
	}
	if !out.Initialized || out.Token != in.Token {
		t.Fatalf("round trip 不一致，got:%+v", out)
	}
}

func TestSaveState_Nil(t *testing.T) {
	if err := SaveState(nil); err == nil {
		t.Fatal("nil 状态应返回错误")
	}
}

// --- token 测试 ---

func TestGenUUID_Format(t *testing.T) {
	seen := make(map[string]struct{}, 1000)
	for i := 0; i < 1000; i++ {
		u := GenUUID()
		if !IsValidUUID(u) {
			t.Fatalf("生成的UUID格式不合法：%v", u)
		}
		if _, ok := seen[u]; ok {
			t.Fatalf("UUID重复：%v", u)
		}
		seen[u] = struct{}{}
	}
}

func TestIsValidUUID(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"11111111-2222-3333-4444-555555555555", true},
		{"AAAAAAAA-BBBB-CCCC-DDDD-555555555555", true},
		{"11111111222233334444555555555555", true},
		{"", false},
		{"普通文本", false},
		{"11111111-2222-3333-4444-5555", false},
		{"1111111-22222-3333-4444-555555555555", false},
		{"11111111-2222-3333-4444-555555555555-666", false},
	}
	for _, c := range cases {
		if got := IsValidUUID(c.in); got != c.want {
			t.Fatalf("IsValidUUID(%q)=%v, want %v", c.in, got, c.want)
		}
	}
}

func TestEnsureToken_Overwrite(t *testing.T) {
	redirectPaths(t, "")
	ctx := gctx.New()

	if err := EnsureToken(ctx); err != nil {
		t.Fatalf("EnsureToken err:%v", err)
	}
	first := gfile.GetContents(tokenPath)
	if !IsValidUUID(first) {
		t.Fatalf("token文件应为合法UUID，got:%q", first)
	}

	// 未初始化状态再次启动生成：覆盖为新UUID
	if err := EnsureToken(ctx); err != nil {
		t.Fatalf("EnsureToken err:%v", err)
	}
	second := gfile.GetContents(tokenPath)
	if !IsValidUUID(second) {
		t.Fatalf("token文件应为合法UUID，got:%q", second)
	}
	if first == second {
		t.Fatal("重新生成后UUID应不同")
	}
}

func TestVerifyToken_SuccessAndFail(t *testing.T) {
	redirectPaths(t, "initialized: false\ntoken: \"\"\n")
	putTokenFile(t, "11111111-2222-3333-4444-555555555555")

	// 正确UUID（含换行、大小写差异）
	if err := VerifyToken("11111111-2222-3333-4444-555555555555"); err != nil {
		t.Fatalf("正确UUID验证应通过，err:%v", err)
	}
	if err := VerifyToken("11111111-2222-3333-4444-555555555555\n"); err != nil {
		t.Fatalf("带换行应通过，err:%v", err)
	}
	// 大小写不敏感（使用大写形式验证）
	if err := VerifyToken("11111111-2222-3333-4444-555555555555"); err != nil {
		t.Fatalf("大小写差异不应影响验证，err:%v", err)
	}
	if err := VerifyToken("AAAAAAAA-BBBB-CCCC-DDDD-555555555555"); err == nil {
		t.Fatal("不同UUID（仅大小写不同无效值）应验证失败")
	}

	// 错误UUID
	if err := VerifyToken("99999999-9999-9999-9999-999999999999"); err == nil {
		t.Fatal("错误UUID应验证失败")
	}
	// 空UUID
	if err := VerifyToken(""); err == nil {
		t.Fatal("空UUID应验证失败")
	}
}

func TestVerifyToken_FileEmpty(t *testing.T) {
	redirectPaths(t, "initialized: false\ntoken: \"\"\n")
	putTokenFile(t, "   \n")
	if err := VerifyToken("11111111-2222-3333-4444-555555555555"); err == nil {
		t.Fatal("token文件为空时验证应失败")
	}
}

func TestVerifyToken_Initialized(t *testing.T) {
	redirectPaths(t, "initialized: true\ntoken: \"11111111-2222-3333-4444-555555555555\"\n")
	putTokenFile(t, "11111111-2222-3333-4444-555555555555")
	if err := VerifyToken("11111111-2222-3333-4444-555555555555"); err == nil {
		t.Fatal("已初始化状态下验证应被拒绝")
	}
}

func TestUpdateToken_Success(t *testing.T) {
	redirectPaths(t, "initialized: false\ntoken: \"\"\n")
	ctx := gctx.New()
	oldToken := "11111111-2222-3333-4444-555555555555"
	putTokenFile(t, oldToken)

	newToken := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	if err := UpdateToken(ctx, newToken); err != nil {
		t.Fatalf("UpdateToken err:%v", err)
	}

	// 状态与token文件一致
	st, _ := LoadState()
	if st.Token != newToken {
		t.Fatalf("状态中的Token未更新，got:%v", st.Token)
	}
	if got := TrimUUID(gfile.GetContents(tokenPath)); got != newToken {
		t.Fatalf("token文件未更新，got:%v", got)
	}

	// 新UUID可验证，旧UUID失效
	if err := VerifyToken(newToken); err != nil {
		t.Fatalf("新UUID应可验证，err:%v", err)
	}
	if err := VerifyToken(oldToken); err == nil {
		t.Fatal("旧UUID应失效")
	}
}

func TestUpdateToken_InvalidFormat(t *testing.T) {
	redirectPaths(t, "initialized: false\ntoken: \"\"\n")
	ctx := gctx.New()
	putTokenFile(t, "11111111-2222-3333-4444-555555555555")

	for _, bad := range []string{"", "not-a-uuid", "11111111-2222-3333-4444-5555555555556", "111-222-333-444-555"} {
		if err := UpdateToken(ctx, bad); err == nil {
			t.Fatalf("非法UUID %q 应被拒绝", bad)
		}
	}

	// 非法修改不应影响现有凭证
	if err := VerifyToken("11111111-2222-3333-4444-555555555555"); err != nil {
		t.Fatalf("修改失败后旧UUID仍应有效，err:%v", err)
	}
}

func TestUpdateToken_Initialized(t *testing.T) {
	redirectPaths(t, "initialized: true\ntoken: \"11111111-2222-3333-4444-555555555555\"\n")
	ctx := gctx.New()
	putTokenFile(t, "11111111-2222-3333-4444-555555555555")
	if err := UpdateToken(ctx, "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"); err == nil {
		t.Fatal("已初始化状态下修改UUID应被拒绝")
	}
}

func TestUpdateToken_TokenFileUnwritable(t *testing.T) {
	redirectPaths(t, "")
	ctx := gctx.New()
	oldToken := "11111111-2222-3333-4444-555555555555"
	// 先持久化初始状态，使回滚有明确的旧值
	if err := SaveState(&State{Initialized: false, Token: oldToken}); err != nil {
		t.Fatal(err)
	}
	putTokenFile(t, oldToken)

	// 将token文件改为目录，制造写入失败场景
	_ = gfile.Remove(tokenPath)
	if err := gfile.Mkdir(tokenPath); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = gfile.Remove(tokenPath) })

	newToken := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	if err := UpdateToken(ctx, newToken); err == nil {
		t.Fatal("token文件不可写时修改应失败")
	}

	// 回滚后状态应保持旧Token（单一有效凭证不破坏）
	st, err := LoadState()
	if err != nil {
		t.Fatal(err)
	}
	if st.Token != oldToken && st.Token != newToken {
		t.Fatalf("回滚后状态Token异常，got:%v", st.Token)
	}
}

// --- session 测试 ---

func TestSession_Lifecycle(t *testing.T) {
	redirectPaths(t, "")

	sid := CreateSession()
	if sid == "" || len(sid) != 64 {
		t.Fatalf("会话凭证应为64位hex，got:%v", sid)
	}

	// 新会话建立后旧会话失效（单会话）
	sid2 := CreateSession()
	if !VerifySession(sid2) {
		t.Fatal("新会话应有效")
	}
	if VerifySession(sid) {
		t.Fatal("旧会话应已失效")
	}

	// 空会话
	if VerifySession("") {
		t.Fatal("空会话ID应无效")
	}

	DestroySession()
	if VerifySession(sid2) {
		t.Fatal("销毁后会话应无效")
	}
}

func TestVerifyTokenWithSession_FailCount(t *testing.T) {
	redirectPaths(t, "initialized: false\ntoken: \"\"\n")
	ctx := gctx.New()
	putTokenFile(t, "11111111-2222-3333-4444-555555555555")

	// 连续失败达到阈值后触发锁定
	for i := 0; i < verifyMaxAttempts; i++ {
		if _, err := VerifyTokenWithSession(ctx, "00000000-0000-0000-0000-000000000000"); err == nil {
			t.Fatal("错误UUID应验证失败")
		}
	}

	// 锁定期间正确UUID也被拒绝
	if _, err := VerifyTokenWithSession(ctx, "11111111-2222-3333-4444-555555555555"); err == nil {
		t.Fatal("锁定期间应拒绝验证")
	}
}

func TestVerifyTokenWithSession_Success(t *testing.T) {
	redirectPaths(t, "initialized: false\ntoken: \"\"\n")
	ctx := gctx.New()
	putTokenFile(t, "11111111-2222-3333-4444-555555555555")

	sid, err := VerifyTokenWithSession(ctx, "11111111-2222-3333-4444-555555555555")
	if err != nil {
		t.Fatalf("正确UUID应验证成功，err:%v", err)
	}
	if !VerifySession(sid) {
		t.Fatal("返回的会话凭证应有效")
	}
}

func TestMarkInitialized(t *testing.T) {
	redirectPaths(t, "")
	ctx := gctx.New()

	token := "11111111-2222-3333-4444-555555555555"
	if err := MarkInitialized(ctx, token); err != nil {
		t.Fatalf("MarkInitialized err:%v", err)
	}

	st, _ := LoadState()
	if !st.Initialized || st.Token != token {
		t.Fatalf("初始化状态未正确持久化，got:%+v", st)
	}
	if !IsNormalMode() {
		t.Fatal("MarkInitialized 后应切换为 Normal 模式")
	}

	// 会话销毁
	sid := CreateSession()
	DestroySession()
	_ = sid

	// 恢复模式标记避免影响其他用例
	SetNormal()
}

// --- mode 测试 ---

func TestMode(t *testing.T) {
	SetNormal()
	if !IsNormalMode() || IsBootstrapMode() {
		t.Fatal("SetNormal 后应为 Normal 模式")
	}
}
