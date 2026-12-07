package connector

import (
	"reflect"
	"testing"

	kt "opsseek/backend/tool/kubernetes"
)

func TestKubernetesPodAddressesUseHostForHostPortsAndHostNetwork(t *testing.T) {
	for _, test := range []struct {
		name string
		pod  kt.PodTarget
		want []string
	}{
		{"pod network", kt.PodTarget{IP: "10.244.0.5", HostIP: "10.0.0.5", Ports: []kt.PodPort{{Port: 8080}}}, []string{"10.244.0.5:8080"}},
		{"host port", kt.PodTarget{IP: "10.244.0.5", HostIP: "10.0.0.5", Ports: []kt.PodPort{{Port: 8080, HostPort: 18080, HostIP: "0.0.0.0"}}}, []string{"10.0.0.5:18080"}},
		{"empty host binding", kt.PodTarget{HostIP: "node.example", Ports: []kt.PodPort{{Port: 8080, HostPort: 18080}}}, []string{"node.example:18080"}},
		{"IPv6 host binding", kt.PodTarget{HostIP: "2001:db8::5", Ports: []kt.PodPort{{Port: 8080, HostPort: 18080, HostIP: "::"}}}, []string{"[2001:db8::5]:18080"}},
		{"explicit host interface", kt.PodTarget{HostIP: "10.0.0.5", Ports: []kt.PodPort{{Port: 8080, HostPort: 18080, HostIP: "192.168.1.5"}}}, []string{"192.168.1.5:18080"}},
		{"host network", kt.PodTarget{IP: "10.244.0.5", HostIP: "10.0.0.5", HostNetwork: true, Ports: []kt.PodPort{{Port: 8080}}}, []string{"10.0.0.5:8080"}},
		{"host address unavailable", kt.PodTarget{IP: "10.244.0.5", Ports: []kt.PodPort{{Port: 8080, HostPort: 18080}}}, []string{}},
		{"wildcard host not emitted", kt.PodTarget{HostIP: "0.0.0.0", HostNetwork: true, Ports: []kt.PodPort{{Port: 8080}}}, []string{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := kubernetesPodAddresses([]kt.PodTarget{test.pod}, ""); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("addresses=%v, want %v", got, test.want)
			}
		})
	}
}

func TestKubernetesPodAddressesPreservePodSelectionAndDeduplicate(t *testing.T) {
	pods := []kt.PodTarget{
		{Name: "first", HostIP: "10.0.0.1", HostNetwork: true, Ports: []kt.PodPort{{Port: 8080}, {Port: 8080}}},
		{Name: "second", HostIP: "10.0.0.2", HostNetwork: true, Ports: []kt.PodPort{{Port: 8080}}},
	}
	if got := kubernetesPodAddresses(pods, "first"); !reflect.DeepEqual(got, []string{"10.0.0.1:8080"}) {
		t.Fatalf("selected pod addresses=%v", got)
	}
}
