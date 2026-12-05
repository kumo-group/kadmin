// Package bootstrap
// @Link https://github.com/kumo-group/kadmin
// @Copyright  Copyright (c) 2023 HotGo CLI
// @Author  Ms <133814250@qq.com>
// @License https://github.com/kumo-group/kadmin/blob/main/LICENSE
package bootstrap

import (
	"os"
	"path/filepath"

	"github.com/gogf/gf/v2/errors/gerror"
)

// dirPerm 目录权限，仅属主可访问
const dirPerm os.FileMode = 0700

// writeFileAtomic 临时文件+原子替换方式写入文件，写入中断时不会写坏原文件
// 同时确保目录存在并收紧目录与文件权限
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return gerror.Wrapf(err, "创建目录失败(%s)", dir)
	}
	// 收紧已存在目录的权限
	if err := os.Chmod(dir, dirPerm); err != nil {
		return gerror.Wrapf(err, "设置目录权限失败(%s)", dir)
	}

	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return gerror.Wrap(err, "创建临时文件失败")
	}
	tmpName := tmp.Name()

	// 成功替换后临时文件已不存在，删除为空操作；失败时清理临时文件
	defer func() {
		_ = os.Remove(tmpName)
	}()

	if _, err = tmp.Write(data); err != nil {
		_ = tmp.Close()
		return gerror.Wrap(err, "写入临时文件失败")
	}
	if err = tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return gerror.Wrap(err, "设置临时文件权限失败")
	}
	if err = tmp.Close(); err != nil {
		return gerror.Wrap(err, "关闭临时文件失败")
	}
	if err = os.Rename(tmpName, path); err != nil {
		return gerror.Wrap(err, "原子替换文件失败")
	}
	return nil
}
