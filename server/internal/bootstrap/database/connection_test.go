// Package database
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/main/LICENSE
package database

import (
	"testing"
)

func TestValidateType(t *testing.T) {
	for _, ok := range []string{"mysql", "pgsql"} {
		if err := ValidateType(ok); err != nil {
			t.Fatalf("类型 %q 应被支持，err:%v", ok, err)
		}
	}
	for _, bad := range []string{"", "sqlite", "mssql", "oracle", "mysql ", "MYSQL"} {
		if err := ValidateType(bad); err == nil {
			t.Fatalf("类型 %q 应被拒绝", bad)
		}
	}
}

func TestFilterInput(t *testing.T) {
	valid := &ConnInput{Type: "mysql", Host: "127.0.0.1", Port: 3306, Username: "root", Database: "kadmin"}
	if err := FilterInput(valid); err != nil {
		t.Fatalf("合法入参应通过，err:%v", err)
	}

	cases := []struct {
		name string
		in   *ConnInput
	}{
		{"类型为空", &ConnInput{Type: "", Host: "127.0.0.1", Port: 3306, Username: "root", Database: "kadmin"}},
		{"类型不支持", &ConnInput{Type: "sqlite", Host: "127.0.0.1", Port: 3306, Username: "root", Database: "kadmin"}},
		{"主机为空", &ConnInput{Type: "mysql", Host: "", Port: 3306, Username: "root", Database: "kadmin"}},
		{"端口为零", &ConnInput{Type: "mysql", Host: "127.0.0.1", Port: 0, Username: "root", Database: "kadmin"}},
		{"端口超限", &ConnInput{Type: "mysql", Host: "127.0.0.1", Port: 65536, Username: "root", Database: "kadmin"}},
		{"用户名为空", &ConnInput{Type: "mysql", Host: "127.0.0.1", Port: 3306, Username: "", Database: "kadmin"}},
		{"数据库为空", &ConnInput{Type: "mysql", Host: "127.0.0.1", Port: 3306, Username: "root", Database: ""}},
	}
	for _, c := range cases {
		if err := FilterInput(c.in); err == nil {
			t.Fatalf("%s 应被拒绝", c.name)
		}
	}
}

func TestBuildNode(t *testing.T) {
	in := &ConnInput{Type: "mysql", Host: "127.0.0.1", Port: 3306, Username: "root", Password: "pass", Database: "kadmin"}
	node := buildNode(in)
	if node.Type != "mysql" || node.Host != "127.0.0.1" || node.Port != "3306" || node.User != "root" || node.Pass != "pass" || node.Name != "kadmin" {
		t.Fatalf("MySQL节点字段不正确：%+v", node)
	}
	if node.Extra == "" {
		t.Fatal("MySQL节点应包含charset/timeout额外参数")
	}

	in.Type = "pgsql"
	node = buildNode(in)
	if node.Type != "pgsql" {
		t.Fatalf("PgSQL节点类型不正确：%v", node.Type)
	}
	if node.Extra == "" {
		t.Fatal("PgSQL节点应包含sslmode/connect_timeout额外参数")
	}
}

func TestOpen_UnsupportedType(t *testing.T) {
	if _, err := Open(&ConnInput{Type: "sqlite"}); err == nil {
		t.Fatal("不支持的类型应在Open层被拒绝")
	}
}
