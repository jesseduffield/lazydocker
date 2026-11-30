package commands

import (
	"os"
	"path/filepath"
	"testing"

	cliconfig "github.com/docker/cli/cli/config"
	ddocker "github.com/docker/cli/cli/context/docker"
	ctxstore "github.com/docker/cli/cli/context/store"
	"github.com/docker/docker/client"
	"github.com/jesseduffield/lazydocker/pkg/config"
	"github.com/stretchr/testify/assert"
)

func TestDetermineDockerHostContextName(t *testing.T) {
	dir := t.TempDir()
	previousDir := cliconfig.Dir()
	cliconfig.SetDir(dir)
	t.Cleanup(func() { cliconfig.SetDir(previousDir) })
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"currentContext":"saved"}`), 0600); err != nil {
		t.Fatal(err)
	}
	storeConfig := ctxstore.NewConfig(
		func() interface{} { return &ddocker.EndpointMeta{} },
		ctxstore.EndpointTypeGetter(ddocker.DockerEndpoint, func() interface{} { return &ddocker.EndpointMeta{} }),
	)
	store := ctxstore.New(cliconfig.ContextStoreDir(), storeConfig)
	for name, host := range map[string]string{
		"saved": "tcp://saved.fixture:2375",
		"ssh":   "ssh://remote.fixture",
		"alias": "",
	} {
		if err := store.CreateOrUpdate(ctxstore.Metadata{
			Name: name,
			Endpoints: map[string]interface{}{
				ddocker.DockerEndpoint: ddocker.EndpointMeta{Host: host},
			},
		}); err != nil {
			t.Fatal(err)
		}
	}

	for _, test := range []struct {
		name, envHost, envContext, wantHost, wantContext string
	}{
		{"saved context", "", "", "tcp://saved.fixture:2375", "saved"},
		{"SSH context override", "", "ssh", "ssh://remote.fixture", "ssh"},
		{"explicit host", "tcp://direct.fixture:2375", "ssh", "tcp://direct.fixture:2375", ""},
		{"default context", "", "default", defaultDockerHost, ""},
		{"named default endpoint", "", "alias", defaultDockerHost, "alias"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(dockerHostEnvKey, test.envHost)
			t.Setenv("DOCKER_CONTEXT", test.envContext)
			host, name, err := determineDockerHost()
			if err != nil {
				t.Fatal(err)
			}
			if host != test.wantHost || name != test.wantContext {
				t.Fatalf("got host %q and context %q, want %q and %q", host, name, test.wantHost, test.wantContext)
			}
		})
	}
}

// TestNewDockerClientVersionNegotiation verifies that newDockerClient allows
// API version negotiation even when DOCKER_API_VERSION is set.
//
// This is a regression test for https://github.com/jesseduffield/lazydocker/issues/715
// where users got "client version 1.25 is too old" errors because FromEnv()
// includes WithVersionFromEnv() which sets manualOverride=true, preventing
// API version negotiation.
func TestNewDockerClientVersionNegotiation(t *testing.T) {
	// Save original env var and restore after test
	originalAPIVersion := os.Getenv("DOCKER_API_VERSION")
	defer func() {
		if originalAPIVersion == "" {
			os.Unsetenv("DOCKER_API_VERSION")
		} else {
			os.Setenv("DOCKER_API_VERSION", originalAPIVersion)
		}
	}()

	// Set DOCKER_API_VERSION to an old version that would cause
	// "client version 1.25 is too old" errors if negotiation is disabled
	os.Setenv("DOCKER_API_VERSION", "1.25")

	t.Run("FromEnv locks version preventing negotiation", func(t *testing.T) {
		// This demonstrates the problematic behavior we're avoiding.
		// When using FromEnv with DOCKER_API_VERSION set, the client
		// version gets locked to 1.25 and negotiation is disabled.
		cli, err := client.NewClientWithOpts(
			client.FromEnv,
			client.WithAPIVersionNegotiation(),
		)
		assert.NoError(t, err)
		defer cli.Close()

		// Version is locked to the env var value
		assert.Equal(t, "1.25", cli.ClientVersion())
	})

	t.Run("newDockerClient allows version negotiation", func(t *testing.T) {
		// Test the actual production function.
		// Use DefaultDockerHost for cross-platform compatibility
		// (unix socket on Linux/macOS, named pipe on Windows).
		cli, err := newDockerClient(client.DefaultDockerHost)
		assert.NoError(t, err)
		defer cli.Close()

		// Version is NOT locked to the env var value (1.25).
		// Instead, it uses the library's default version and will negotiate
		// with the server on first request. This is the key difference that
		// fixes the "version too old" error.
		assert.NotEqual(t, "1.25", cli.ClientVersion(),
			"client version should not be locked to DOCKER_API_VERSION env var")
	})
}

// TestIsProjectScoped covers the predicate that drives whether the
// project/services panels appear and whether the containers panel filters by
// project. The "outside compose dir + -p" case is the regression we fixed
// after PR #776 silently disabled it.
func TestIsProjectScoped(t *testing.T) {
	cases := []struct {
		name                   string
		inDockerComposeProject bool
		projectName            string
		want                   bool
	}{
		{"inside compose dir, no -p", true, "", true},
		{"inside compose dir, with -p", true, "myproject", true},
		{"outside compose dir, no -p", false, "", false},
		{"outside compose dir, with -p", false, "myproject", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &DockerCommand{
				InDockerComposeProject: tc.inDockerComposeProject,
				Config:                 &config.AppConfig{ProjectName: tc.projectName},
			}
			assert.Equal(t, tc.want, c.IsProjectScoped())
		})
	}
}
