package gui

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/docker/docker/api/types/container"
	timetypes "github.com/docker/docker/api/types/time"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/fatih/color"
	"github.com/jesseduffield/lazydocker/pkg/commands"
	"github.com/jesseduffield/lazydocker/pkg/tasks"
	"github.com/jesseduffield/lazydocker/pkg/utils"
)

func (gui *Gui) renderContainerLogsToMain(container *commands.Container) tasks.TaskFunc {
	return gui.NewTickerTask(TickerTaskOpts{
		Func: func(ctx context.Context, notifyStopped chan struct{}) {
			gui.renderContainerLogsToMainAux(container, ctx, notifyStopped)
		},
		Duration: time.Millisecond * 200,
		// TODO: see why this isn't working (when switching from Top tab to Logs tab in the services panel, the tops tab's content isn't removed)
		Before:     func(ctx context.Context) { gui.clearMainView() },
		Wrap:       gui.Config.UserConfig.Gui.WrapMainPanel,
		Autoscroll: true,
	})
}

func (gui *Gui) renderContainerLogsToMainAux(container *commands.Container, ctx context.Context, notifyStopped chan struct{}) {
	gui.clearMainView()
	defer func() {
		notifyStopped <- struct{}{}
	}()

	mainView := gui.Views.Main

	if clearedAt, ok := gui.logsClearedAtFor(container.ID); ok {
		// hint for quiet or exited containers, which would otherwise show a blank tab
		hint := fmt.Sprintf(gui.Tr.LogsClearedAt, clearedAt.Format("15:04:05 MST"))
		fmt.Fprintln(mainView, utils.ColoredString(hint, color.FgHiBlack))
	}

	if err := gui.writeContainerLogs(container, ctx, mainView, gui.logsSinceForMainView(container)); err != nil {
		gui.Log.Error(err)
	}

	// if we are here because the task has been stopped, we should return
	// if we are here then the container must have exited, meaning we should wait until it's back again before
	ticker := time.NewTicker(time.Millisecond * 100)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			result, err := container.Inspect()
			if err != nil {
				// if we get an error, then the container has probably been removed so we'll get out of here
				gui.Log.Error(err)
				return
			}
			if result.State.Running {
				return
			}
		}
	}
}

func (gui *Gui) renderLogsToStdout(container *commands.Container) {
	stop := make(chan os.Signal, 1)
	defer signal.Stop(stop)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		signal.Notify(stop, os.Interrupt)
		<-stop
		cancel()
	}()

	if err := gui.g.Suspend(); err != nil {
		gui.Log.Error(err)
		return
	}

	defer func() {
		if err := gui.g.Resume(); err != nil {
			gui.Log.Error(err)
		}
	}()

	if err := gui.writeContainerLogs(container, ctx, os.Stdout, gui.Config.UserConfig.Logs.Since); err != nil {
		gui.Log.Error(err)
		return
	}

	gui.promptToReturn()
}

func (gui *Gui) promptToReturn() {
	if !gui.Config.UserConfig.Gui.ReturnImmediately {
		fmt.Fprintf(os.Stdout, "\n\n%s", utils.ColoredString(gui.Tr.PressEnterToReturn, color.FgGreen))

		// wait for enter press
		if _, err := fmt.Scanln(); err != nil {
			gui.Log.Error(err)
		}
	}
}

func (gui *Gui) writeContainerLogs(ctr *commands.Container, ctx context.Context, writer io.Writer, since string) error {
	readCloser, err := gui.DockerCommand.Client.ContainerLogs(ctx, ctr.ID, container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Timestamps: gui.Config.UserConfig.Logs.Timestamps,
		Since:      since,
		Tail:       gui.Config.UserConfig.Logs.Tail,
		Follow:     true,
	})
	if err != nil {
		gui.Log.Error(err)
		return err
	}
	defer readCloser.Close()

	if !ctr.DetailsLoaded() {
		// loop until the details load or context is cancelled, using timer
		ticker := time.NewTicker(time.Millisecond * 100)
		defer ticker.Stop()
	outer:
		for {
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
				if ctr.DetailsLoaded() {
					break outer
				}
			}
		}
	}

	if ctr.Details.Config.Tty {
		_, err = io.Copy(writer, readCloser)
		if err != nil {
			return err
		}
	} else {
		_, err = stdcopy.StdCopy(writer, writer, readCloser)
		if err != nil {
			return err
		}
	}

	return nil
}

// logsClearedAtFor returns when the given container's logs were last cleared.
func (gui *Gui) logsClearedAtFor(id string) (time.Time, bool) {
	gui.Mutexes.LogsClearedAtMutex.Lock()
	defer gui.Mutexes.LogsClearedAtMutex.Unlock()

	clearedAt, ok := gui.logsClearedAt[id]
	return clearedAt, ok
}

// logsSinceForMainView returns the 'since' value to use when streaming a
// container's logs into the main view: the user's configured value, unless the
// logs were cleared more recently than that, in which case the clear time.
func (gui *Gui) logsSinceForMainView(ctr *commands.Container) string {
	clearedAt, ok := gui.logsClearedAtFor(ctr.ID)
	return logsSince(gui.Config.UserConfig.Logs.Since, clearedAt, ok, time.Now())
}

func logsSince(configured string, clearedAt time.Time, cleared bool, now time.Time) string {
	if !cleared {
		return configured
	}

	clearedSince := formatLogsTimestamp(clearedAt)
	if configured == "" {
		return clearedSince
	}

	configuredTs, err := timetypes.GetTimestamp(configured, now)
	if err != nil {
		return clearedSince
	}
	configuredSecs, configuredNanos, err := timetypes.ParseTimestamps(configuredTs, 0)
	if err != nil {
		return clearedSince
	}

	if time.Unix(configuredSecs, configuredNanos).After(clearedAt) {
		return configured
	}

	return clearedSince
}

func formatLogsTimestamp(t time.Time) string {
	return fmt.Sprintf("%d.%09d", t.Unix(), t.Nanosecond())
}

// containerForLogs returns the container whose logs the given side panel would
// render in the main view, if that panel is currently on its logs tab.
func (gui *Gui) containerForLogs(viewName string) (*commands.Container, bool) {
	switch viewName {
	case gui.Views.Containers.Name():
		if gui.Panels.Containers.ContextState.GetCurrentMainTab().Key != "logs" {
			return nil, false
		}
		ctr, err := gui.Panels.Containers.GetSelectedItem()
		if err != nil {
			return nil, false
		}
		return ctr, true
	case gui.Views.Services.Name():
		if gui.Panels.Services.ContextState.GetCurrentMainTab().Key != "logs" {
			return nil, false
		}
		service, err := gui.Panels.Services.GetSelectedItem()
		if err != nil || service.Container == nil {
			return nil, false
		}
		return service.Container, true
	}

	return nil, false
}

// handleClearLogs clears the logs shown in the main view for the selected
// container or service. The clear persists for the rest of the session: when
// the logs are rendered again only lines written after the clear are shown.
func (gui *Gui) handleClearLogs() error {
	if gui.popupPanelFocused() {
		return nil
	}

	viewName := gui.currentViewName()
	if viewName == gui.Views.Main.Name() {
		// the main view shows the logs of whichever side panel focused it
		viewName = gui.currentSideViewName()
	}

	ctr, ok := gui.containerForLogs(viewName)
	if !ok {
		return nil
	}

	gui.Mutexes.LogsClearedAtMutex.Lock()
	gui.logsClearedAt[ctr.ID] = time.Now()
	gui.Mutexes.LogsClearedAtMutex.Unlock()

	// restart the logs stream so that it picks up the new 'since' value
	gui.State.Panels.Main.ObjectKey = ""
	if viewName == gui.Views.Containers.Name() {
		return gui.Panels.Containers.HandleSelect()
	}
	return gui.Panels.Services.HandleSelect()
}
