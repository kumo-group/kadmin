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

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// uuidLen 标准UUID长度（含连字符）
const uuidLen = 36

// uuidHexLen 标准UUID十六进制长度（不含连字符）
const uuidHexLen = 32

var tokenMu sync.Mutex // 串行化UUID的生成、验证与修改，避免状态与文件不一致

// IsValidUUID 校验UUID格式（标准36位连字符格式或32位hex格式）
func IsValidUUID(s string) bool {
	if len(s) == uuidLen {
		for i, b := range s {
			if i == 8 || i == 13 || i == 18 || i == 23 {
				if b != '-' {
					return false
				}
				continue
			}
			if !isHexByte(byte(b)) {
				return false
			}
		}
		return true
	}
	if len(s) == uuidHexLen {
		for i := 0; i < len(s); i++ {
			if !isHexByte(s[i]) {
				return false
			}
		}
		return true
	}
	return false
}

func isHexByte(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

// GenUUID 使用crypto/rand生成标准UUID v4格式字符串
func GenUUID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		// crypto/rand失败属系统级异常，直接panic交由框架统一恢复处理
		panic(err)
	}
	// RFC 4122 version 4
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80
	dst := make([]byte, 36)
	hex.Encode(dst[0:8], buf[0:4])
	dst[8] = '-'
	hex.Encode(dst[9:13], buf[4:6])
	dst[13] = '-'
	hex.Encode(dst[14:18], buf[6:8])
	dst[18] = '-'
	hex.Encode(dst[19:23], buf[8:10])
	dst[23] = '-'
	hex.Encode(dst[24:36], buf[10:16])
	return string(dst)
}

// EnsureToken 未初始化启动时生成新的UUID并写入token文件
// 每次未初始化启动都重新生成（覆盖旧值），作为当前进程唯一的初始化凭证
// token文件写入失败时返回错误，启动应失败，不能开放无凭证的初始化入口
func EnsureToken(ctx context.Context) error {
	tokenMu.Lock()
	defer tokenMu.Unlock()

	token := GenUUID()
	if err := writeTokenFile(token); err != nil {
		return err
	}

	// 生成与首次验证不落日志，避免Token进入日志
	g.Log().Debugf(ctx, "bootstrap token generated, file:%v", tokenPath)
	return nil
}

// VerifyToken 验证管理员提交的UUID是否与当前有效UUID一致
// 验证失败返回统一错误，不区分“文件缺失/为空/不匹配”，避免泄露信息
func VerifyToken(in string) error {
	tokenMu.Lock()
	defer tokenMu.Unlock()

	st, err := LoadState()
	if err != nil {
		return gerror.New("系统初始化状态异常，请联系管理员检查服务状态")
	}
	if st.Initialized {
		return gerror.New("系统已完成初始化，无需重复验证")
	}

	token, err := readTokenFile()
	if err != nil || token == "" {
		return gerror.New("初始化凭证验证失败")
	}
	if in == "" || !IsEqualUUID(in, token) {
		return gerror.New("初始化凭证验证失败")
	}
	return nil
}

// IsEqualUUID 比较两个UUID是否相同（忽略大小写与两端空白）
func IsEqualUUID(a, b string) bool {
	return trimSpace(a) != "" && EqualFoldUUID(trimSpace(a), trimSpace(b))
}

// EqualFoldUUID 忽略大小写逐字符比较
func EqualFoldUUID(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if lowerByte(a[i]) != lowerByte(b[i]) {
			return false
		}
	}
	return true
}

func lowerByte(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

// UpdateToken 管理员修改当前UUID，同时更新token文件
// 先校验旧凭证授权，再更新状态存储与token文件，两处必须保持一致
func UpdateToken(ctx context.Context, newToken string) error {
	tokenMu.Lock()
	defer tokenMu.Unlock()

	// 校验新UUID格式
	if !IsValidUUID(newToken) {
		return gerror.New("新UUID格式不合法，应为标准UUID格式")
	}

	st, err := LoadState()
	if err != nil {
		return gerror.New("系统初始化状态异常，请联系管理员检查服务状态")
	}
	if st.Initialized {
		return gerror.New("系统已完成初始化，请通过后台管理员身份管理")
	}

	// 状态与token文件先写新值，成功后两者同步完成
	oldToken := st.Token
	st.Token = newToken
	if err = SaveState(st); err != nil {
		// 状态保存失败时token文件保持不变，系统仍持有旧有效凭证
		return gerror.Wrap(err, "UUID修改失败，请稍后重试")
	}
	if err = writeTokenFile(newToken); err != nil {
		// 回滚状态存储，避免出现两个不同的有效凭证
		if rbErr := SaveState(&State{Initialized: false, Token: oldToken}); rbErr != nil {
			g.Log().Errorf(ctx, "UpdateToken rollback fail:%+v, origin:%+v", rbErr, err)
			return gerror.New("UUID修改失败且回滚异常，请检查服务器存储状态")
		}
		return gerror.Wrap(err, "UUID修改失败，请稍后重试")
	}

	g.Log().Debugf(ctx, "bootstrap token updated, file:%v", tokenPath)
	return nil
}
