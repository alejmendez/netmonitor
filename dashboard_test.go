package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"image/png"
	"os"
	"testing"
	"time"
)

func TestDashboard(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	a.Settings().SetTheme(theme.DarkTheme())
	w := a.NewWindow("Test")
	d := &dashboard{app: a, win: w, list: container.NewVBox(), span: 5 * time.Minute, resolveGateway: func() (string, error) { return "192.168.1.1", nil }}
	d.build()
	w.Resize(fyne.NewSize(1100, 940))
	w.Show()
	if len(d.hosts) != 3 {
		t.Fatalf("destinos %d", len(d.hosts))
	}
	now := time.Now()
	for i := 0; i < 60; i++ {
		at := now.Add(time.Duration(i-60) * time.Second)
		s := []Sample{{At: at, State: ok, MS: 0.5}, {At: at, State: ok, MS: 2}, {At: at, State: ok, MS: 3}}
		if i > 28 && i < 40 {
			s[1].State = lost
			s[2].State = lost
		}
		d.apply(s, at)
	}
	if d.hosts[1].stats.Interruptions != 1 || d.hosts[1].stats.Lost != 11 {
		t.Fatal("estadísticas de interfaz")
	}
	if p := os.Getenv("NETMONITOR_TEST_SCREENSHOT"); p != "" {
		f, e := os.Create(p)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		if e = png.Encode(f, w.Canvas().Capture()); e != nil {
			t.Fatal(e)
		}
	}
}

func TestGatewayRefresh(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	w := a.NewWindow("Test")
	ip := "192.168.1.1"
	d := &dashboard{app: a, win: w, list: container.NewVBox(), span: time.Minute, resolveGateway: func() (string, error) { return ip, nil }}
	d.build()
	h := d.hosts[0]
	if h.target.IP != ip || !h.target.AutoGateway {
		t.Fatalf("%+v", h.target)
	}
	h.target.Name = "Mi gateway"
	ip = "192.168.50.1"
	if err := d.refreshGateway(); err != nil {
		t.Fatal(err)
	}
	if h.target.IP != ip || h.target.Name != "Mi gateway" {
		t.Fatalf("%+v", h.target)
	}
	h.target.AutoGateway = false
	ip = "10.0.0.1"
	if err := d.refreshGateway(); err != nil {
		t.Fatal(err)
	}
	if h.target.IP != "192.168.50.1" {
		t.Fatal("manual IP overwritten")
	}
}
