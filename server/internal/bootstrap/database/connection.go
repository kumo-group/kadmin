// Package database
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/main/LICENSE
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
)

// 连接测试超时，避免不可达地址长时间阻塞初始化向导
const connectTimeout = 10 * time.Second

// 支持的数据库类型白名单
const (
	TypeMySQL = "mysql"
	TypePgSQL = "pgsql"
)

// ConnInput 数据库连接配置（接口入参统一转换结构）
type ConnInput struct {
	Type     string
	Host     string
	Port     int
	Username string
	Password string
	Database string
}

// TestResult 连接测试结果
type TestResult struct {
	Charset string
	Version string
}

// ValidateType 白名单校验数据库类型，不支持的一律拒绝
func ValidateType(t string) error {
	switch t {
	case TypeMySQL, TypePgSQL:
		return nil
	default:
		return gerror.Newf("不支持的数据库类型：%s，仅支持 mysql 或 pgsql", t)
	}
}

// buildNode 将连接入参转换为GoFrame数据库配置节点
func buildNode(in *ConnInput) gdb.ConfigNode {
	node := gdb.ConfigNode{
		Type: in.Type,
		Host: in.Host,
		Port: fmt.Sprintf("%d", in.Port),
		User: in.Username,
		Pass: in.Password,
		Name: in.Database,
	}

	switch in.Type {
	case TypeMySQL:
		// 与现有项目配置保持一致的连接参数（charset/超时）
		node.Extra = fmt.Sprintf("charset=utf8mb4&timeout=%s&parseTime=true&loc=Local", connectTimeout)
	case TypePgSQL:
		// pgsql驱动额外参数使用key=value格式
		node.Extra = fmt.Sprintf("sslmode=disable&connect_timeout=%d", int(connectTimeout.Seconds()))
	}
	return node
}

// Open 创建独立数据库连接（不读写全局 g.DB() 配置）
func Open(in *ConnInput) (db gdb.DB, err error) {
	if err = ValidateType(in.Type); err != nil {
		return nil, err
	}

	db, err = gdb.New(buildNode(in))
	if err != nil {
		return nil, gerror.Wrap(err, "创建数据库连接失败")
	}
	return db, nil
}

// TestConnection 测试数据库连接，仅验证连通性不执行任何初始化SQL
// 返回的服务器信息不包含密码等敏感内容
func TestConnection(ctx context.Context, in *ConnInput) (res *TestResult, err error) {
	db, err := Open(in)
	if err != nil {
		return
	}
	defer func() {
		if closeErr := db.Close(ctx); closeErr != nil {
			_ = closeErr
		}
	}()

	// 通过查询服务器版本验证连通性
	queryOne := func(sql string) (string, error) {
		result, qErr := db.GetCore().Query(ctx, sql)
		if qErr != nil {
			return "", qErr
		}
		arr := result.Array()
		if len(arr) == 0 {
			return "", nil
		}
		return arr[0].String(), nil
	}

	switch in.Type {
	case TypeMySQL:
		version, qErr := queryOne("SELECT VERSION()")
		if qErr != nil {
			return nil, gerror.Wrap(qErr, "数据库连接失败，请检查连接配置")
		}

		// 字符集查询失败不影响连接测试结果
		charset, _ := queryOne("SELECT @@character_set_server")
		return &TestResult{Version: version, Charset: charset}, nil

	case TypePgSQL:
		version, qErr := queryOne("SELECT version()")
		if qErr != nil {
			return nil, gerror.Wrap(qErr, "数据库连接失败，请检查连接配置")
		}
		return &TestResult{Version: version}, nil
	}

	return nil, gerror.Newf("不支持的数据库类型：%s", in.Type)
}

// FilterInput 接口层校验（入口参数合法性），不做数据库访问
func FilterInput(in *ConnInput) error {
	if err := ValidateType(in.Type); err != nil {
		return err
	}
	if in.Host == "" {
		return gerror.New("主机地址不能为空")
	}
	if in.Port <= 0 || in.Port > 65535 {
		return gerror.New("端口不合法")
	}
	if in.Username == "" {
		return gerror.New("用户名不能为空")
	}
	if in.Database == "" {
		return gerror.New("数据库名称不能为空")
	}
	return nil
}
