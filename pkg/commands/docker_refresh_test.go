package commands

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/sirupsen/logrus"
)

func TestGetContainersInspectsOnlyNewOrChangedContainers(t *testing.T) {
	var inspectRequests atomic.Int32
	summaries := []container.Summary{
		{ID: "one", State: "running", Status: "Up 2 minutes"},
		{ID: "two", State: "running", Status: "Up 5 minutes"},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1.41/containers/json":
			_, _ = fmt.Fprint(w, `[{
				"Id":"one","Names":["/one"],"State":"`+summaries[0].State+`","Status":"`+summaries[0].Status+`"
			},{
				"Id":"two","Names":["/two"],"State":"`+summaries[1].State+`","Status":"`+summaries[1].Status+`"
			}]`)
		case strings.HasPrefix(r.URL.Path, "/v1.41/containers/") && strings.HasSuffix(r.URL.Path, "/json"):
			inspectRequests.Add(1)
			_, _ = fmt.Fprint(w, `{"Id":"inspected"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	cli, err := client.NewClientWithOpts(client.WithHost(server.URL), client.WithVersion("1.41"))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	command := &DockerCommand{Client: cli, Log: logrus.NewEntry(logrus.New())}

	containers, err := command.GetContainers(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := inspectRequests.Load(); got != 2 {
		t.Fatalf("new containers: got %d inspect requests, want 2", got)
	}

	containers, err = command.GetContainers(containers)
	if err != nil {
		t.Fatal(err)
	}
	if got := inspectRequests.Load(); got != 2 {
		t.Fatalf("unchanged containers: got %d inspect requests, want 2", got)
	}

	summaries[1].Status = "Up 6 minutes"
	_, err = command.GetContainers(containers)
	if err != nil {
		t.Fatal(err)
	}
	if got := inspectRequests.Load(); got != 3 {
		t.Fatalf("one changed container: got %d inspect requests, want 3", got)
	}

	summaries[0].State = "exited"
	summaries[0].Status = "Exited (0)"
	_, err = command.GetContainers(containers)
	if err != nil {
		t.Fatal(err)
	}
	if got := inspectRequests.Load(); got != 4 {
		t.Fatalf("one state change: got %d inspect requests, want 4", got)
	}
}
