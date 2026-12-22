// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build !linux && !darwin && !windows

package manage

import (
	"fmt"
	"os"
	"runtime"
)

// dataRenameAt 在缺少独占重命名实现的平台拒绝移动文件。
func dataRenameAt(from *os.File, fromName string, to *os.File, toName string) error {
	return fmt.Errorf("atomic no-replace rename is not supported on %s", runtime.GOOS)
}
