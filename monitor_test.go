package main

import (
	"bytes"
	"encoding/csv"
	"testing"
	"time"
)

func TestParsePing(t *testing.T) {
	tests := []struct {
		out string
		ms  float64
		ok  bool
	}{
		{"Respuesta desde 1.1.1.1: bytes=32 tiempo=3ms TTL=58", 3, true},
		{"Respuesta desde 192.168.3.1: bytes=32 tiempo<1m TTL=64", 0.5, true},
		{"Reply from 192.168.1.1: bytes=32 time<1ms TTL=64", 0.5, true},
		{"64 bytes from 1.1.1.1: icmp_seq=1 ttl=57 time=2.35 ms", 2.35, true},
		{"Respuesta desde 192.168.1.10: Host de destino inaccesible.", 0, false},
		{"Tiempo de espera agotado para esta solicitud.", 0, false},
		{"Reply from 127.0.0.1: time=1ms TTL=128", 1, true},
	}
	for _, v := range tests {
		ms, ok := parsePing(v.out)
		if ok != v.ok || ms != v.ms {
			t.Errorf("%q: %v, %v", v.out, ms, ok)
		}
	}
}
func TestStats(t *testing.T) {
	var s Stats
	for _, v := range []Sample{{State: ok, MS: 2}, {State: lost}, {State: lost}, {State: ok, MS: 4}, {State: probeError}, {State: lost}} {
		s.Add(v)
	}
	if s.Interruptions != 2 || s.Lost != 3 || s.Received != 2 || s.Errors != 1 || s.Loss() != 60 || s.Mean() != 3 || s.Max != 4 {
		t.Fatalf("%+v", s)
	}
}
func TestCSV(t *testing.T) {
	var b bytes.Buffer
	l, e := newLogger(&b)
	if e != nil {
		t.Fatal(e)
	}
	e = l.WriteRound([]Target{{Name: "Fibra", IP: "192.168.1.1"}, {Name: "Internet", IP: "1.1.1.1"}}, []Sample{{At: time.Now(), State: ok, MS: 3}, {At: time.Now(), State: lost}})
	if e != nil {
		t.Fatal(e)
	}
	rows, e := csv.NewReader(&b).ReadAll()
	if e != nil || len(rows) != 3 || rows[1][4] != "3.00" || rows[2][4] != "" {
		t.Fatalf("%v %v", rows, e)
	}
}
func TestAddress(t *testing.T) {
	if !validIP("192.168.1.1") || validIP("-n") || validIP("1.1.1.1 &") || validIP("::1") {
		t.Fatal("validación incorrecta")
	}
}
func TestGraph(t *testing.T) {
	g := newGraph()
	now := time.Now()
	g.Update([]Sample{{At: now.Add(-2 * time.Second), State: ok, MS: 2}, {At: now.Add(-time.Second), State: lost}, {At: now, State: ok, MS: 20}}, now, time.Minute)
	img := g.render(400, 100)
	if img.Bounds().Dx() != 400 {
		t.Fatal("gráfico inválido")
	}
}
