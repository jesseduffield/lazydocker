package gui

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazydocker/pkg/config"
)

type mouseCaptureTestScreen struct {
	tcell.Screen
	enabled bool
}

func (screen *mouseCaptureTestScreen) EnableMouse(...tcell.MouseFlags) {
	screen.enabled = true
}

func (screen *mouseCaptureTestScreen) DisableMouse() {
	screen.enabled = false
}

func TestUpdateMouseCaptureAllowsNativeSelectionInMainView(t *testing.T) {
	originalScreen := gocui.Screen
	screen := &mouseCaptureTestScreen{enabled: true}
	gocui.Screen = screen
	t.Cleanup(func() {
		gocui.Screen = originalScreen
	})

	gui := &Gui{
		g:      &gocui.Gui{Mouse: true},
		Config: &config.AppConfig{UserConfig: &config.UserConfig{}},
	}

	gui.updateMouseCapture("main")
	if gui.g.Mouse || screen.enabled {
		t.Fatal("expected mouse capture to be disabled in the main view")
	}

	gui.updateMouseCapture("containers")
	if !gui.g.Mouse || !screen.enabled {
		t.Fatal("expected mouse capture to be restored outside the main view")
	}
}

func TestUpdateMouseCaptureRespectsIgnoreMouseEvents(t *testing.T) {
	originalScreen := gocui.Screen
	screen := &mouseCaptureTestScreen{}
	gocui.Screen = screen
	t.Cleanup(func() {
		gocui.Screen = originalScreen
	})

	gui := &Gui{
		g: &gocui.Gui{},
		Config: &config.AppConfig{
			UserConfig: &config.UserConfig{
				Gui: config.GuiConfig{IgnoreMouseEvents: true},
			},
		},
	}

	gui.updateMouseCapture("containers")
	if gui.g.Mouse || screen.enabled {
		t.Fatal("expected globally ignored mouse events to remain disabled")
	}
}
