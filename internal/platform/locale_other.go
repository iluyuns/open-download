//go:build !windows

package platform

import (
	"os"
	"strings"
)

// LocaleTag 系统语言
func LocaleTag() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := os.Getenv(key)
		if v == "" || v == "C" || v == "POSIX" {
			continue
		}
		if i := strings.IndexByte(v, '.'); i > 0 {
			v = v[:i]
		}
		return NormalizeLocale(v)
	}
	return "en"
}
