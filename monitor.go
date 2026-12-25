package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type Target struct {
	Name        string
	IP          string
	AutoGateway bool `json:",omitempty"`
}
type Sample struct {
	At     time.Time
	MS     float64
	State  string
	Detail string
}

const (
	ok         = "OK"
	lost       = "SIN_RESPUESTA"
	probeError = "ERROR"
)

// Some localized Windows ping responses truncate "ms" to "m".
var elapsedPattern = regexp.MustCompile(`(?i)(?:time|tiempo|temps|zeit|tempo)?\s*([=<])\s*([0-9]+(?:[.,][0-9]+)?)\s*m(?:s|\b)`)
var ttlPattern = regexp.MustCompile(`(?i)\bttl\s*=`)

func parsePing(output string) (float64, bool) {
	for _, line := range strings.Split(output, "\n") {
		if !ttlPattern.MatchString(line) {
			continue
		}
		m := elapsedPattern.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		v, err := strconv.ParseFloat(strings.ReplaceAll(m[2], ",", "."), 64)
		if err == nil {
			if m[1] == "<" {
				v /= 2
			}
			return v, true
		}
	}
	return 0, false
}

func validIP(s string) bool {
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() != nil && !strings.Contains(s, ":")
}

func ping(ctx context.Context, ip string, at time.Time) Sample {
	s := Sample{At: at, State: lost}
	child, cancel := context.WithTimeout(ctx, 1300*time.Millisecond)
	defer cancel()
	args := []string{"-n", "-c", "1", "-W", "1", ip}
	if runtime.GOOS == "windows" {
		args = []string{"-4", "-n", "1", "-w", "800", ip}
	}
	if runtime.GOOS == "darwin" {
		args = []string{"-n", "-c", "1", "-W", "800", ip}
	}
	cmd := exec.CommandContext(child, "ping", args...)
	hideConsole(cmd)
	out, err := cmd.CombinedOutput()
	if ms, found := parsePing(string(out)); found {
		s.MS = ms
		s.State = ok
		return s
	}
	if child.Err() == context.DeadlineExceeded {
		s.Detail = "Tiempo de espera del proceso"
		return s
	}
	if ctx.Err() != nil {
		s.State = probeError
		s.Detail = "Cancelado"
		return s
	}
	if err != nil {
		if _, exit := err.(*exec.ExitError); !exit {
			s.State = probeError
			s.Detail = err.Error()
			return s
		}
	}
	// Some Windows ping failures return exit status zero (e.g. unreachable).
	s.Detail = "Sin respuesta ICMP válida"
	return s
}

type Stats struct {
	Received, Lost, Errors, Interruptions int
	Sum, Max                              float64
	Down                                  bool
	DownSince                             time.Time
	Last                                  Sample
}

func (s *Stats) Add(v Sample) {
	s.Last = v
	switch v.State {
	case ok:
		s.Received++
		s.Sum += v.MS
		if v.MS > s.Max {
			s.Max = v.MS
		}
		s.Down = false
	case lost:
		s.Lost++
		if !s.Down {
			s.Interruptions++
			s.DownSince = v.At
			s.Down = true
		}
	default:
		s.Errors++
	}
}
func (s Stats) Mean() float64 {
	if s.Received == 0 {
		return 0
	}
	return s.Sum / float64(s.Received)
}
func (s Stats) Loss() float64 {
	n := s.Received + s.Lost
	if n == 0 {
		return 0
	}
	return 100 * float64(s.Lost) / float64(n)
}

type Logger struct{ w *csv.Writer }

func newLogger(dst io.Writer) (*Logger, error) {
	l := &Logger{csv.NewWriter(dst)}
	err := l.w.Write([]string{"fecha_hora", "nombre", "ip", "estado", "latencia_ms", "detalle"})
	l.w.Flush()
	if err == nil {
		err = l.w.Error()
	}
	return l, err
}
func (l *Logger) WriteRound(targets []Target, samples []Sample) error {
	for i, s := range samples {
		ms := ""
		if s.State == ok {
			ms = strconv.FormatFloat(s.MS, 'f', 2, 64)
		}
		if err := l.w.Write([]string{s.At.Format(time.RFC3339Nano), targets[i].Name, targets[i].IP, s.State, ms, s.Detail}); err != nil {
			return err
		}
	}
	l.w.Flush()
	return l.w.Error()
}
func probeRound(ctx context.Context, targets []Target, at time.Time) []Sample {
	type result struct {
		i int
		s Sample
	}
	ch := make(chan result, len(targets))
	for i, t := range targets {
		go func(i int, t Target) { ch <- result{i, ping(ctx, t.IP, at)} }(i, t)
	}
	out := make([]Sample, len(targets))
	for range targets {
		r := <-ch
		out[r.i] = r.s
	}
	return out
}
func describe(s Stats) string {
	if s.Received+s.Lost+s.Errors == 0 {
		return "Esperando la primera medición"
	}
	n := s.Received + s.Lost
	avg := "—"
	max := "—"
	if s.Received > 0 {
		avg = fmt.Sprintf("%.1f ms", s.Mean())
		max = fmt.Sprintf("%.1f ms", s.Max)
	}
	return fmt.Sprintf("Media %s   •   Máx. %s   •   Pérdida %.1f%% (%d/%d)   •   Cortes %d   •   Errores %d", avg, max, s.Loss(), s.Lost, n, s.Interruptions, s.Errors)
}
