package pinyin

import (
	"strings"
	"unicode"
)

// 简单的中文拼音首字母映射表（常用字）
var pinyinMap = map[rune]string{
	'啊': "A", '阿': "A", '埃': "A", '挨': "A", '哎': "A", '唉': "A", '哀': "A", '皑': "A", '癌': "A", '蔼': "A",
	'八': "B", '巴': "B", '扒': "B", '叭': "B", '吧': "B", '笆': "B", '疤': "B", '捌': "B", '跋': "B", '靶': "B",
	'才': "C", '材': "C", '财': "C", '裁': "C", '采': "C", '彩': "C", '菜': "C", '蔡': "C", '餐': "C", '参': "C",
	'大': "D", '呆': "D", '歹': "D", '傣': "D", '戴': "D", '带': "D", '殆': "D", '代': "D", '贷': "D", '袋': "D",
	'额': "E", '恶': "E", '而': "E", '儿': "E", '耳': "E", '尔': "E", '饵': "E", '洱': "E", '二': "E", '贰': "E",
	'发': "F", '罚': "F", '筏': "F", '伐': "F", '乏': "F", '阀': "F", '法': "F", '珐': "F", '番': "F", '帆': "F",
	'个': "G", '各': "G", '给': "G", '根': "G", '跟': "G", '耕': "G", '更': "G", '庚': "G", '羹': "G", '埂': "G",
	'哈': "H", '骸': "H", '孩': "H", '海': "H", '氦': "H", '亥': "H", '害': "H", '骇': "H", '酣': "H", '憨': "H",
	// 为简化实现，这里只列出部分常用字
	// 实际使用时建议使用第三方拼音库如 github.com/mozillazg/go-pinyin
}

// GetInitials 获取中文字符串的拼音首字母（小写）
// 如果是英文或数字，直接返回小写
func GetInitials(s string) string {
	if s == "" {
		return ""
	}

	var result strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) && r < 128 {
			// 英文字母转小写
			result.WriteRune(unicode.ToLower(r))
		} else if unicode.IsDigit(r) {
			// 数字
			result.WriteRune(r)
		} else if initial, ok := pinyinMap[r]; ok {
			// 中文字符转小写
			result.WriteString(strings.ToLower(initial))
		} else {
			// 其他字符，尝试使用简单规则
			result.WriteString(strings.ToLower(getSimpleInitial(r)))
		}
	}

	return result.String()
}

// getSimpleInitial 简单的中文首字母获取（基于Unicode区间）
func getSimpleInitial(r rune) string {
	// 这是一个非常简化的实现
	// 实际项目中应该使用专业的拼音库
	if r >= 0x4e00 && r <= 0x9fa5 {
		// 中文字符范围
		code := int(r)
		// 简单的分组映射
		switch {
		case code >= 0x4e00 && code < 0x4f00:
			return "A"
		case code >= 0x4f00 && code < 0x5000:
			return "B"
		case code >= 0x5000 && code < 0x5200:
			return "C"
		case code >= 0x5200 && code < 0x5400:
			return "D"
		case code >= 0x5400 && code < 0x5600:
			return "E"
		case code >= 0x5600 && code < 0x5800:
			return "F"
		case code >= 0x5800 && code < 0x5a00:
			return "G"
		case code >= 0x5a00 && code < 0x5c00:
			return "H"
		case code >= 0x5c00 && code < 0x5e00:
			return "J"
		case code >= 0x5e00 && code < 0x6000:
			return "K"
		case code >= 0x6000 && code < 0x6200:
			return "L"
		case code >= 0x6200 && code < 0x6400:
			return "M"
		case code >= 0x6400 && code < 0x6600:
			return "N"
		case code >= 0x6600 && code < 0x6800:
			return "P"
		case code >= 0x6800 && code < 0x6a00:
			return "Q"
		case code >= 0x6a00 && code < 0x6c00:
			return "R"
		case code >= 0x6c00 && code < 0x6e00:
			return "S"
		case code >= 0x6e00 && code < 0x7000:
			return "T"
		case code >= 0x7000 && code < 0x7200:
			return "W"
		case code >= 0x7200 && code < 0x7400:
			return "X"
		case code >= 0x7400 && code < 0x7600:
			return "Y"
		default:
			return "Z"
		}
	}
	return ""
}
