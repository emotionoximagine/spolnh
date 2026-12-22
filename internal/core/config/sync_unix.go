// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package config

import (
	"errors"
	"os"
)

// syncDirectory 刷新目录项，并合并同步和关闭错误。
func syncDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}
