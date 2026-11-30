package gui

import (
	"strings"
	"testing"

	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazycore/pkg/boxlayout"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/jesseduffield/lazydocker/pkg/i18n"
	"github.com/jesseduffield/lazydocker/pkg/utils"
)

func TestDockerContextInformation(t *testing.T) {
	gui := &Gui{
		g:             &gocui.Gui{},
		Config:        &config.AppConfig{Version: "v0.25.2"},
		DockerCommand: &commands.DockerCommand{},
		Tr:            &i18n.TranslationSet{Donate: "Donate"},
	}
	if got := gui.getInformationContent(); got != "v0.25.2" {
		t.Fatalf("unexpected default footer %q", got)
	}
	gui.DockerCommand.ContextName = "build-host"
	if got := gui.getInformationContent(); got != "v0.25.2 @build-host" {
		t.Fatalf("unexpected named context footer %q", got)
	}
	gui.g.Mouse = true
	if got := utils.Decolorise(gui.getInformationContent()); got != "Donate v0.25.2 @build-host" {
		t.Fatalf("unexpected mouse-enabled footer %q", got)
	}
}

func TestContextFooterFitsNarrowTerminal(t *testing.T) {
	gui := &Gui{DockerCommand: &commands.DockerCommand{ContextName: strings.Repeat("x", 100)}}
	const width = 40
	children := gui.infoSectionChildren(width, "v0.25.2 @"+gui.DockerCommand.ContextName, "busy")
	dimensions := boxlayout.ArrangeWindows(&boxlayout.Box{Direction: boxlayout.COLUMN, Children: children}, 0, 0, width, 1)
	if information := dimensions["information"]; information.X1 != width-1 {
		t.Fatalf("footer extends beyond the window: %v", information)
	}
	if options := dimensions["options"]; options.X1 < options.X0 {
		t.Fatalf("options panel has no room: %v", options)
	}
}
