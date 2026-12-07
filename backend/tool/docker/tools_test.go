package docker

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/go-connections/nat"
	"opsseek/backend/mcpserver/docker/client"
)

func TestValidateContainerPath(t *testing.T) {
	for _, path := range []string{"", "relative.log", "/var/log/../etc/passwd", "/"} {
		if _, err := validateContainerPath(path); err == nil {
			t.Errorf("validateContainerPath(%q) succeeded", path)
		}
	}
	if got, err := validateContainerPath("/var/log/app.log"); err != nil || got != "/var/log/app.log" {
		t.Fatalf("validateContainerPath = %q, %v", got, err)
	}
}

func TestContainerListenersResolvesHostBindings(t *testing.T) {
	for _, test := range []struct{ name, daemon, binding, want string }{
		{"remote IPv4", "tcp://10.0.0.5:2375", "0.0.0.0", "10.0.0.5"},
		{"remote domain", "tcp://docker.example:2376", "", "docker.example"},
		{"remote IPv6", "tcp://[2001:db8::5]:2376", "::", "2001:db8::5"},
		{"HTTPS domain", "https://docker.example:2376", "0.0.0.0", "docker.example"},
		{"local socket", "unix:///var/run/docker.sock", "0.0.0.0", "0.0.0.0"},
		{"local socket IPv6 wildcard", "unix:///var/run/docker.sock", "::", "0.0.0.0"},
		{"explicit interface", "tcp://docker.example:2375", "192.168.1.20", "192.168.1.20"},
		{"loopback stays local", "tcp://docker.example:2375", "127.0.0.1", "127.0.0.1"},
		{"wildcard daemon is not an address", "tcp://0.0.0.0:2375", "0.0.0.0", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			inspect := container.InspectResponse{NetworkSettings: &container.NetworkSettings{
				NetworkSettingsBase: container.NetworkSettingsBase{Ports: nat.PortMap{nat.Port("8080/tcp"): {{HostIP: test.binding, HostPort: "18080"}}}},
			}}
			got := containerListeners(inspect, test.daemon)
			if test.want == "" {
				if len(got) != 0 {
					t.Fatalf("unexpected listeners: %+v", got)
				}
				return
			}
			want := []ContainerListener{{Address: test.want, Port: 18080, Protocol: "tcp"}}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("listeners=%+v, want %+v", got, want)
			}
		})
	}
}

func TestContainerListenersHostNetworkUsesDeclaredPortsOnly(t *testing.T) {
	for _, daemon := range []string{"tcp://docker.example:2375", "unix:///var/run/docker.sock"} {
		inspect := container.InspectResponse{
			ContainerJSONBase: &container.ContainerJSONBase{HostConfig: &container.HostConfig{NetworkMode: "host"}},
			Config:            &container.Config{ExposedPorts: nat.PortSet{nat.Port("8080/tcp"): {}}},
		}
		got := containerListeners(inspect, daemon)
		want := []ContainerListener{{Address: dockerListenerHost("", daemon), Port: 8080, Protocol: "tcp"}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("host listeners=%+v, want %+v", got, want)
		}
		inspect.Config.ExposedPorts = nil
		if got := containerListeners(inspect, daemon); len(got) != 0 {
			t.Fatalf("invented host ports: %+v", got)
		}
	}
}

func TestContainerListenersDeduplicatesResolvedWildcardBindings(t *testing.T) {
	inspect := container.InspectResponse{NetworkSettings: &container.NetworkSettings{
		NetworkSettingsBase: container.NetworkSettingsBase{Ports: nat.PortMap{nat.Port("8080/tcp"): {{HostIP: "0.0.0.0", HostPort: "18080"}, {HostIP: "::", HostPort: "18080"}}}},
	}}
	if got := containerListeners(inspect, "tcp://docker.example:2375"); len(got) != 1 {
		t.Fatalf("duplicate endpoints: %+v", got)
	}
}

func TestContainerListenersUsesConnectedDaemonWithoutExec(t *testing.T) {
	inspect := container.InspectResponse{NetworkSettings: &container.NetworkSettings{
		NetworkSettingsBase: container.NetworkSettingsBase{Ports: nat.PortMap{nat.Port("8080/tcp"): {{HostIP: "0.0.0.0", HostPort: "18080"}}}},
	}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead && r.URL.Path == "/_ping" {
			w.Header().Set("API-Version", "1.47")
			return
		}
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/containers/orders/json") {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(inspect)
			return
		}
		t.Errorf("unexpected Docker call (no exec allowed): %s %s", r.Method, r.URL.Path)
		http.Error(w, "unexpected call", http.StatusNotFound)
	}))
	defer server.Close()
	got, err := ContainerListeners(t.Context(), ContainerListenersInput{ConnectionInput: client.ConnectionInput{DockerHost: server.URL}, ContainerName: "orders"})
	want := []ContainerListener{{Address: "127.0.0.1", Port: 18080, Protocol: "tcp"}}
	if err != nil || !reflect.DeepEqual(got.Listeners, want) {
		t.Fatalf("listeners=%+v error=%v, want %+v", got, err, want)
	}
}

func TestResolveContainerIdentifierRejectsInternalDatabaseID(t *testing.T) {
	if _, err := resolveContainerIdentifier("251683f4-d022-4153-886a-2eec581bf110", ""); err == nil {
		t.Fatal("database UUID must not be sent to Docker")
	}
	if got, err := resolveContainerIdentifier("", "orders-api"); err != nil || got != "orders-api" {
		t.Fatalf("external container name = %q, %v", got, err)
	}
}

func TestContainerListenersPrefersPublishedPortAndFallsBackToNetworkAddress(t *testing.T) {
	listeners := containerListeners(container.InspectResponse{NetworkSettings: &container.NetworkSettings{
		NetworkSettingsBase: container.NetworkSettingsBase{Ports: nat.PortMap{
			nat.Port("8080/tcp"): {{HostIP: "127.0.0.1", HostPort: "18080"}},
			nat.Port("9090/tcp"): nil,
		}},
		Networks: map[string]*network.EndpointSettings{
			"default": {IPAddress: "172.20.0.8"},
		},
	}}, "tcp://docker.example:2375")
	if len(listeners) != 2 || listeners[0] != (ContainerListener{Address: "127.0.0.1", Port: 18080, Protocol: "tcp"}) || listeners[1] != (ContainerListener{Address: "172.20.0.8", Port: 9090, Protocol: "tcp"}) {
		t.Fatalf("listeners = %#v", listeners)
	}
}
