package components

import (
	"strings"

	"github.com/damongolding/immich-kiosk/internal/immich"
	"github.com/damongolding/immich-kiosk/internal/utils"
)

func CreateDataTag(tags []immich.Tag) string {
	clean := make([]string, 0, len(tags))

	for _, tag := range tags {
		clean = append(clean, utils.SanitizeClassName(tag.Value))
	}

	return strings.Join(clean, " ")
}

// SlideRandom returns the CSS class of a random slide direction if the transition is "slide-random".
func SlideRandom(transition string) (string, bool) {
	if !strings.EqualFold(transition, "slide-random") {
		return "", false
	}

	return utils.RandomItem([]string{"transition-slide-left", "transition-slide-right", "transition-slide-up", "transition-slide-down"}), true
}

// PushRandom returns the CSS class of a random push direction if the transition is "push-random".
func PushRandom(transition string) (string, bool) {
	if !strings.EqualFold(transition, "push-random") {
		return "", false
	}

	return utils.RandomItem([]string{"transition-push-left", "transition-push-right", "transition-push-up", "transition-push-down"}), true
}
