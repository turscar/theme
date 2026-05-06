package theme

import (
	"image/color"
	"os"
	"sync"

	"charm.land/lipgloss/v2"
)

func LightDark(light, dark string) color.Color {
	lightDark := sync.OnceValue(func() lipgloss.LightDarkFunc {
		hasDark := lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
		return lipgloss.LightDark(hasDark)
	})()
	return lightDark(lipgloss.Color(light), lipgloss.Color(dark))
}
