package components

import (
	"bytes"
	"context"
	"regexp"
	"testing"

	"github.com/damongolding/immich-kiosk/internal/common"
	"github.com/damongolding/immich-kiosk/internal/config"
)

func TestVideoRandomTransition(t *testing.T) {
	tests := []struct {
		transition string
		want       string
	}{
		{"push-random", `<div class="frame transition-push-(left|right|up|down)"`},
		{"slide-random", `<div class="frame transition-slide-(left|right|up|down)"`},
		{"push-left", `<div class="frame"`},
		{"", `<div class="frame"`},
	}

	for _, tt := range tests {
		t.Run(tt.transition, func(t *testing.T) {
			viewData := common.ViewData{
				Config: config.Config{Transition: tt.transition, DisableUI: true},
				Assets: []common.ViewImageData{{}},
			}

			var html bytes.Buffer
			if err := Video(viewData, "").Render(context.Background(), &html); err != nil {
				t.Fatal(err)
			}

			if !regexp.MustCompile(tt.want).Match(html.Bytes()) {
				t.Errorf("no match for %s in %.200s", tt.want, html.String())
			}
		})
	}
}
