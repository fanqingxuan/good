package pinyin

import (
	"strings"

	"github.com/mozillazg/go-pinyin"
)

// GetInitials 获取中文字符串的拼音首字母（小写）
// 如果是英文或数字，直接返回小写
func GetInitials(s string) string {
	if s == "" {
		return ""
	}

	args := pinyin.NewArgs()
	args.Style = pinyin.FirstLetter // 只获取首字母
	args.Fallback = func(r rune, a pinyin.Args) []string {
		// 对于非中文字符，返回原字符的小写形式
		return []string{strings.ToLower(string(r))}
	}

	result := pinyin.Slug(s, args)
	// 移除连字符，只保留连续的字母
	return strings.ReplaceAll(result, "-", "")
}
