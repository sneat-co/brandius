package dbo4brandius

import (
	"strings"
	"testing"
)

func TestMaker_Validate(t *testing.T) {
	tests := []struct {
		name    string
		maker   Maker
		wantErr []string
	}{
		{name: "empty", wantErr: []string{"missing required field", "title"}},
		{name: "only title", maker: Maker{Title: "Only title"}, wantErr: []string{"missing required field", "assetTypes"}},
		{name: "valid", maker: Maker{Title: "Only title", AssetTypes: []string{"cars"}}},
		{name: "valid with URL", maker: Maker{Title: "Toyota", AssetTypes: []string{"cars"}, WebsiteURL: "https://toyota.com"}},
		{name: "invalid title", maker: Maker{Title: "   ", AssetTypes: []string{"cars"}}, wantErr: []string{"title"}},
		{name: "invalid URL", maker: Maker{Title: "Toyota", AssetTypes: []string{"cars"}, WebsiteURL: " : invalid"}, wantErr: []string{"bad value for field [websiteURL]"}},
		{name: "invalid model", maker: Maker{Title: "Toyota", AssetTypes: []string{"cars"}, Models: []string{""}}, wantErr: []string{"bad value for field [models[0]]", "missing required field"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.maker.Validate()
			if len(tt.wantErr) == 0 {
				if err != nil {
					t.Fatalf("Validate() returned unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() passed while expecting errors: %v", tt.wantErr)
			}
			for _, want := range tt.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("Validate() error %q does not contain %q", err, want)
				}
			}
		})
	}
}
