// Package bootstrap
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/main/LICENSE
package bootstrap

import (
	"path/filepath"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gfile"
	"gopkg.in/yaml.v3"
)

// 状态文件路径，统一管理，禁止在其他模块拼接
// 默认相对于服务运行目录（与 storage/cache、storage/diskqueue 等既有运行目录约定一致）
var (
	statePath = filepath.Join("storage", "bootstrap", "state.yaml")
	tokenPath = filepath.Join("storage", "bootstrap", "token.txt")
)

// StateFilePerm 状态文件权限，仅属主可读写
const StateFilePerm = 0600

// TokenFilePerm token文件权限，仅属主可读写
const TokenFilePerm = 0600

// State Bootstrap 状态，系统判断是否完成初始化的权威依据
type State struct {
	Initialized bool   `json:"initialized" yaml:"initialized"` // 是否已经完成初始化
	Token       string `json:"token" yaml:"token"`             // 当前有效的 Bootstrap UUID
}

// StatePath 获取状态文件路径
func StatePath() string {
	return statePath
}

// TokenPath 获取token文件路径
func TokenPath() string {
	return tokenPath
}

// setPaths 测试辅助：重定向状态与token文件路径
func setPaths(state, token string) {
	statePath, tokenPath = state, token
}

// LoadState 读取 Bootstrap 状态
// 文件不存在时视为未初始化；文件损坏时返回错误，由调用方决定是否中止启动
func LoadState() (*State, error) {
	if !gfile.Exists(statePath) {
		return &State{}, nil
	}

	j, err := gjson.LoadYaml(gfile.GetBytes(statePath))
	if err != nil {
		return nil, gerror.Wrapf(err, "Bootstrap状态文件解析失败(%s)", statePath)
	}

	return &State{
		Initialized: j.Get("initialized").Bool(),
		Token:       j.Get("token").String(),
	}, nil
}

// SaveState 原子化持久化 Bootstrap 状态（临时文件写入成功后重命名替换）
func SaveState(st *State) error {
	if st == nil {
		return gerror.New("状态不能为空")
	}

	data, err := yaml.Marshal(st)
	if err != nil {
		return gerror.Wrap(err, "Bootstrap状态序列化失败")
	}

	if err = writeFileAtomic(statePath, data, StateFilePerm); err != nil {
		return gerror.Wrapf(err, "持久化Bootstrap状态失败(%s)", statePath)
	}
	return nil
}

// writeTokenFile 原子化写入token文件
func writeTokenFile(token string) error {
	if err := writeFileAtomic(tokenPath, []byte(token), TokenFilePerm); err != nil {
		return gerror.Wrapf(err, "写入token文件失败(%s)", tokenPath)
	}
	return nil
}

// readTokenFile 读取token文件内容（不含空白字符）
func readTokenFile() (string, error) {
	if !gfile.Exists(tokenPath) {
		return "", nil
	}
	content := gfile.GetContents(tokenPath)
	if content == "" {
		return "", gerror.Newf("token文件为空(%s)", tokenPath)
	}
	return TrimUUID(content), nil
}

// TrimUUID 去除UUID两端空白与换行
func TrimUUID(s string) string {
	return trimSpace(s)
}

// trimUUID helper（避免直接依赖strings包名冲突时统一调整）
func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && isSpaceByte(s[start]) {
		start++
	}
	for end > start && isSpaceByte(s[end-1]) {
		end--
	}
	return s[start:end]
}

func isSpaceByte(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	}
	return false
}
