package ports

import (
	"reflect"
	"testing"
)

const dockerPS = "web\tnginx:1.27\t0.0.0.0:8080->80/tcp, :::8080->80/tcp\n" +
	"db\tpostgres:16\t[::]:5432->5432/tcp, 0.0.0.0:5432->5432/tcp\n" +
	"cache\tredis:7\t6379/tcp\n"

const podmanPS = "pt-e2e\tdocker.io/library/nginx:latest\t0.0.0.0:8096->80/tcp\n" +
	"dns\tquay.io/acme/dns:2\t0.0.0.0:5353->53/udp\n"

func TestParseContainerPSDocker(t *testing.T) {
	got := parseContainerPS(dockerPS)
	want := map[string]Container{
		"8080/tcp": {Name: "web", Image: "nginx:1.27"},
		"5432/tcp": {Name: "db", Image: "postgres:16"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseContainerPS(docker) = %+v, esperaba %+v", got, want)
	}
}

func TestParseContainerPSPodmanAndUDP(t *testing.T) {
	got := parseContainerPS(podmanPS)
	if c := got["8096/tcp"]; c.Name != "pt-e2e" || c.Image != "docker.io/library/nginx:latest" {
		t.Errorf("8096/tcp = %+v", c)
	}
	if c := got["5353/udp"]; c.Name != "dns" {
		t.Errorf("5353/udp = %+v", c)
	}
	if _, ok := got["5353/tcp"]; ok {
		t.Error("el protocolo udp no debe registrarse como tcp")
	}
}

func TestParseContainerPSRangeAndManyPorts(t *testing.T) {
	got := parseContainerPS("multi\tapp:1\t0.0.0.0:8000-8002->8000-8002/tcp, 0.0.0.0:9000->90/tcp, 80/tcp\n")
	for _, key := range []string{"8000/tcp", "8001/tcp", "8002/tcp", "9000/tcp"} {
		if c := got[key]; c.Name != "multi" || c.Image != "app:1" {
			t.Errorf("%s = %+v, esperaba multi/app:1", key, c)
		}
	}
	if len(got) != 4 {
		t.Errorf("esperaba 4 puertos, obtuve %d: %+v", len(got), got)
	}
	if _, ok := got["8003/tcp"]; ok {
		t.Error("el rango no debe pasarse de 8002")
	}
}

func TestParseContainerPSUnpublishedBlankAndEmpty(t *testing.T) {
	if got := parseContainerPS(""); len(got) != 0 {
		t.Errorf("salida vacía debe dar tabla vacía, obtuve %+v", got)
	}
	got := parseContainerPS("\n\r\nsolo-nombre\n\nidle\talpine\t\nx\ty\t80/tcp, 443/tcp\n   \n")
	if len(got) != 0 {
		t.Errorf("sin puertos publicados no debe haber entradas, obtuve %+v", got)
	}
}

func TestParseContainerPSIgnoresBadRanges(t *testing.T) {
	got := parseContainerPS("a\ti\t0.0.0.0:9-3->1-2/tcp, 0.0.0.0:99999->1/tcp, 0.0.0.0:abc->1/tcp\n")
	if len(got) != 0 {
		t.Errorf("rangos inválidos deben ignorarse, obtuve %+v", got)
	}
}

func TestEnrichContainers(t *testing.T) {
	list := []Port{
		{Port: 8080, Protocol: "tcp", PID: 5, Process: "docker-proxy", IsMine: false, Risk: RiskInfra, RiskReason: "infraestructura de contenedores"},
		{Port: 8080, Protocol: "udp", PID: 6, Process: "other"},
		{Port: 3000, Protocol: "tcp", PID: 7, Process: "node", Risk: RiskNone},
	}
	table := map[string]Container{"8080/tcp": {Name: "web", Image: "nginx"}}
	got := enrichContainers(list, table, "docker")

	c := got[0]
	if c.Container != "web" || c.Image != "nginx" || c.ContainerCLI != "docker" {
		t.Errorf("faltan los datos del contenedor: %+v", c)
	}
	if !c.IsDev || !c.IsMine || c.Risk != RiskNone || c.RiskReason != "" {
		t.Errorf("la fila del contenedor debe ser dev, mía y sin riesgo: %+v", c)
	}
	if got[1] != list[1] || got[2] != list[2] {
		t.Errorf("los puertos ajenos no deben cambiar: %+v %+v", got[1], got[2])
	}
	if list[0].Container != "" {
		t.Error("enrichContainers no debe mutar la lista original")
	}
}

func TestEnrichContainersFirstCLIWins(t *testing.T) {
	list := []Port{{Port: 80, Protocol: "tcp"}}
	list = enrichContainers(list, map[string]Container{"80/tcp": {Name: "a", Image: "i"}}, "docker")
	list = enrichContainers(list, map[string]Container{"80/tcp": {Name: "b", Image: "j"}}, "podman")
	if list[0].Container != "a" || list[0].ContainerCLI != "docker" {
		t.Errorf("el primer CLI debe conservarse: %+v", list[0])
	}
}

func TestStopArgsRejectsBadInput(t *testing.T) {
	for _, name := range []string{"", "; rm", "a b", "-rf", "web;ls", "$(x)", "é"} {
		if _, err := stopArgs("docker", name); err == nil {
			t.Errorf("stopArgs(docker, %q) debió fallar", name)
		}
		if err := StopContainer("docker", name); err == nil {
			t.Errorf("StopContainer(docker, %q) debió fallar", name)
		}
	}
	for _, cli := range []string{"", "rm", "/bin/sh", "Docker", "podman "} {
		if _, err := stopArgs(cli, "web"); err == nil {
			t.Errorf("stopArgs(%q, web) debió fallar", cli)
		}
		if err := StopContainer(cli, "web"); err == nil {
			t.Errorf("StopContainer(%q, web) debió fallar", cli)
		}
	}
}

func TestStopArgsBuildsCommand(t *testing.T) {
	got, err := stopArgs("podman", "my_web-1.a")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"stop", "my_web-1.a"}; !reflect.DeepEqual(got, want) {
		t.Errorf("stopArgs = %v, esperaba %v", got, want)
	}
}
