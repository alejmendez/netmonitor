package main

import "testing"

func TestWindowsGateway(t *testing.T) {
	output := `IPv4 Tabla de enrutamiento
 Rutas activas:
 Destino de red        Máscara de red   Puerta de enlace  Interfaz       Métrica
 0.0.0.0        0.0.0.0        192.168.50.1     192.168.50.100     65
 0.0.0.0        0.0.0.0        10.0.0.1         10.0.0.20          25
 0.0.0.0        0.0.0.0        En vínculo       10.1.0.2           10
 10.0.0.0       255.255.255.0  En vínculo       10.0.0.20          281
 Rutas persistentes:
 0.0.0.0        0.0.0.0        192.168.99.1     1`
	if got := parseWindowsGateway(output); got != "10.0.0.1" {
		t.Fatalf("gateway: %q", got)
	}
	if got := parseWindowsGateway("0.0.0.0 0.0.0.0 192.168.99.1 1"); got != "" {
		t.Fatalf("persistent: %q", got)
	}
}
func TestGatewayParsers(t *testing.T) {
	if got := parseLinuxGateway("default via 10.0.0.1 dev eth0 metric 100\ndefault via 192.168.1.1 dev wlan0 metric 20"); got != "192.168.1.1" {
		t.Fatal(got)
	}
	if got := parseDarwinGateway("route to: default\ngateway: 192.168.2.1\ninterface: en0"); got != "192.168.2.1" {
		t.Fatal(got)
	}
}
func TestMigration(t *testing.T) {
	v := migrateTargets([]Target{{Name: "Router de fibra", IP: "192.168.1.1"}, {Name: "Mi router", IP: "192.168.1.1"}})
	if v[0].Name != gatewayName || !v[0].AutoGateway || v[0].IP != "" || v[1].AutoGateway || v[1].Name != "Mi router" {
		t.Fatalf("%+v", v)
	}
}
