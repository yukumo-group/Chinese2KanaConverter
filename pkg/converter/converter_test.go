package converter

import (
	"testing"

	"github.com/yukumo-group/Chinese2KanaConverter/internal/cpyconverter"
	"github.com/yukumo-group/Chinese2KanaConverter/pkg/polyphonic"
)

// TestWithManager tests the converter with manager
func TestWithManager(t *testing.T) {
	t.Parallel()
	err := cpyconverter.InitGSEDict(
		"./testdata/dict.txt",
	)
	if err != nil {
		t.Error(err)
	}
	newManager := polyphonic.NewManager()
	newManager.AddPolyphonic(
		"都会区",
		"dū huì qū",
	)
	const expectedKanaRes string = "トゥーホイチュイ"
	res, err := SingleChinesePieceToKana(
		"都会区",
		&Config{
			UseHeteronym: true,
		},
	)
	if err != nil {
		t.Error(err)
	}
	if res != expectedKanaRes {
		t.Errorf(
			"expected %s, got %s",
			expectedKanaRes,
			res,
		)
	}
}

// TestLoadDictName tests loading of dict name
func TestLoadDictName(t *testing.T) {
	t.Parallel()
	testData := "班级"
	expectedData := "パンチー"
	err := cpyconverter.InitDefaultDict(
		"zh",
	)
	if err != nil {
		t.Fatal(err)
	}
	converted, err := SingleChinesePieceToKana(
		testData,
		&Config{
			UseHeteronym: false,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if converted != expectedData {
		t.Fatalf(
			"expected %s, got %s",
			expectedData,
			converted,
		)
	}
}
