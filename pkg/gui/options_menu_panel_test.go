package gui

import (
	"testing"

	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/jesseduffield/lazydocker/pkg/gui/types"
	"github.com/jesseduffield/lazydocker/pkg/i18n"
	"github.com/stretchr/testify/assert"
)

func TestOptionsMenuShortcut(t *testing.T) {
	g, err := gocui.NewGui(gocui.NewGuiOpts{Headless: true, Width: 100, Height: 40})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()

	userConfig := config.GetDefaultConfig()
	cfg := &config.AppConfig{UserConfig: &userConfig}
	gui := &Gui{
		g:             g,
		Config:        cfg,
		DockerCommand: &commands.DockerCommand{Config: cfg},
		Log:           commands.NewDummyLog(),
		Tr:            &i18n.TranslationSet{Remove: "Remove", Pause: "Pause"},
	}
	if err := gui.createAllViews(); err != nil {
		t.Fatal(err)
	}
	gui.setPanels()
	assert.NoError(t, gui.handleEnterMain(g, gui.Views.Containers))
	assert.NoError(t, gui.handleCreateOptionsMenu(g, gui.Views.Main))

	var pressed []string
	for _, item := range gui.Panels.Menu.List.GetItems() {
		item.OnPress = func() error {
			assert.Same(t, gui.Views.Main, g.CurrentView())
			pressed = append(pressed, item.LabelColumns[0])
			return nil
		}
	}

	var shortcut *Binding
	for _, binding := range gui.GetInitialKeybindings() {
		if binding.ViewName == "menu" && binding.Key == 'p' {
			assert.Nil(t, shortcut)
			shortcut = binding
		}
	}
	if !assert.NotNil(t, shortcut) {
		return
	}
	_, err = g.SetCurrentView("main")
	assert.NoError(t, err)
	assert.NoError(t, shortcut.Handler(g, gui.Views.Menu))
	assert.Empty(t, pressed)
	_, err = g.SetCurrentView("menu")
	assert.NoError(t, err)

	gui.Panels.Menu.List.Filter(func(item *types.MenuItem, _ int) bool {
		return item.LabelColumns[0] != "p"
	})
	assert.NoError(t, shortcut.Handler(g, gui.Views.Menu))
	assert.True(t, gui.Views.Menu.Visible)
	assert.Empty(t, pressed)

	gui.Panels.Menu.FilterAndSort()
	assert.NoError(t, shortcut.Handler(g, gui.Views.Menu))
	assert.Equal(t, []string{"p"}, pressed)
	assert.False(t, gui.Views.Menu.Visible)
	assert.NoError(t, shortcut.Handler(g, gui.Views.Menu))
	assert.Equal(t, []string{"p"}, pressed)

	// A custom command with the same label is not a shortcut.
	assert.NoError(t, gui.Menu(CreateMenuOptions{Items: []*types.MenuItem{{Label: "p"}}}))
	assert.NoError(t, shortcut.Handler(g, gui.Views.Menu))
	assert.True(t, gui.Views.Menu.Visible)
	assert.Equal(t, []string{"p"}, pressed)
}
