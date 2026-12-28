package language

import (
	"fmt"
)

// PinyinWithAccent defines pinyin with accent
type PinyinWithAccent struct {
	Pinyin string
	Accent int
}

// ParsePinyinWithAccent parses pinyin with accent
func ParsePinyinWithAccent(
	pinyinString string,
) (*PinyinWithAccent, error) {
	length := len(pinyinString)
	if len(pinyinString) < 1 {
		return nil, fmt.Errorf(
			"the length of pinyin string should be larger than %d, got %d",
			1,
			length,
		)
	}
	convertedPinyin := []rune(pinyinString)
	for i, token := range convertedPinyin {
		if token >= '0' && token <= '9' {
			resultPinyin := string(convertedPinyin[:i])
			if i < len(convertedPinyin)-1 {
				resultPinyin += string(convertedPinyin[i+1:])
			}
			convertedAccent := int(token - '0')
			return &PinyinWithAccent{
				Pinyin: resultPinyin,
				Accent: convertedAccent,
			}, nil
		}
	}
	return &PinyinWithAccent{
		Pinyin: pinyinString,
		Accent: 0,
	}, nil
}

// Equals checks if two pinyins are equal
func (pwa *PinyinWithAccent) Equals(
	another *PinyinWithAccent,
) bool {
	return pwa.Accent == another.Accent &&
		pwa.Pinyin == another.Pinyin
}
