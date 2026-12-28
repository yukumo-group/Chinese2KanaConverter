package language

import (
	"testing"
)

// testParse tests the parsing of pinyin
func testParse(
	t *testing.T,
	testData string,
	expectedData *PinyinWithAccent,
) {
	parsedData, err := ParsePinyinWithAccent(
		testData,
	)
	if err != nil {
		t.Fatal(err)
	}
	isData3EqualsExpected := parsedData.Equals(
		expectedData,
	)
	if !isData3EqualsExpected {
		t.Fatalf(
			"the data parsed is not the same as the expected data: parsed: accent %d, pinyin %s, original: accent %d, pinyin %s",
			parsedData.Accent,
			parsedData.Pinyin,
			expectedData.Accent,
			expectedData.Pinyin,
		)
	}
}

// TestParsePinyin tests parsing for pinyin
func TestParsePinyin(t *testing.T) {
	t.Parallel()
	testParse(
		t,
		"bao4",
		&PinyinWithAccent{
			Pinyin: "bao",
			Accent: 4,
		},
	)
	testParse(
		t,
		"bao",
		&PinyinWithAccent{
			Pinyin: "bao",
			Accent: 0,
		},
	)
	testParse(
		t,
		"b3ao",
		&PinyinWithAccent{
			Pinyin: "bao",
			Accent: 3,
		},
	)
	testParse(
		t,
		"3bao",
		&PinyinWithAccent{
			Pinyin: "bao",
			Accent: 3,
		},
	)
	testParse(
		t,
		"a",
		&PinyinWithAccent{
			Pinyin: "a",
			Accent: 0,
		},
	)
	testParse(
		t,
		"a1",
		&PinyinWithAccent{
			Pinyin: "a",
			Accent: 1,
		},
	)
	testParse(
		t,
		"1a",
		&PinyinWithAccent{
			Pinyin: "a",
			Accent: 1,
		},
	)
}
