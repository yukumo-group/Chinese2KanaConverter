package converter

import (
	"github.com/yukumo-group/Chinese2KanaConverter/internal/cpyconverter"
	"github.com/yukumo-group/Chinese2KanaConverter/internal/japconverter"
	"github.com/yukumo-group/Chinese2KanaConverter/internal/language"
)

// Config defines configuration for convertion
type Config struct {
	UseHeteronym bool
}

// SingleChinesePieceToKana converts single piece of Chinese to kana
func SingleChinesePieceToKana(
	chineseText string,
	config *Config,
) (string, error) {
	result := ""
	chunks := language.SeparateToChunks(
		chineseText,
	)
	for _, chunk := range chunks {
		if chunk.IsChinese {
			pinyins := cpyconverter.ToPinyin(
				chunk.Text,
				config.UseHeteronym,
			)
			kanas, err := japconverter.ToKana(
				pinyins,
			)
			if err != nil {
				return result, err
			}
			result += kanas
		} else {
			result += japconverter.OthersToKana(
				chunk.Text,
			)
		}
	}
	return result, nil
}
