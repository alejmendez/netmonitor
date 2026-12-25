package main

import (
	"context"
	"errors"
	"net"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const gatewayName = "Puerta de enlace predeterminada"

// Windows route print lists active IPv4 routes as five columns. The metric
// includes interface cost. Ignore the persistent-routes section (four columns)
// and on-link routes, which do not identify a next-hop IP.
func parseWindowsGateway(output string) string {
	best := int(^uint(0) >> 1)
	gateway := ""
	for _, line := range strings.Split(output, "\n") {
		f := strings.Fields(line)
		if len(f) != 5 || f[0] != "0.0.0.0" || f[1] != "0.0.0.0" || !usableGateway(f[2]) || !validIP(f[3]) {
			continue
		}
		m, err := strconv.Atoi(f[4])
		if err == nil && m >= 0 && m < best {
			best = m
			gateway = f[2]
		}
	}
	return gateway
}

func usableGateway(s string) bool {
	if !validIP(s) {
		return false
	}
	ip := net.ParseIP(s)
	return !ip.IsUnspecified() && !ip.IsLoopback() && !ip.IsMulticast()
}

func parseLinuxGateway(output string) string {
	best := int(^uint(0) >> 1)
	gateway := ""
	for _, line := range strings.Split(output, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[0] != "default" {
			continue
		}
		via := ""
		m := 0
		for i := 1; i+1 < len(f); i++ {
			switch f[i] {
			case "via":
				via = f[i+1]
			case "metric":
				v, e := strconv.Atoi(f[i+1])
				if e == nil {
					m = v
				}
			}
		}
		if usableGateway(via) && m < best {
			best = m
			gateway = via
		}
	}
	return gateway
}

func parseDarwinGateway(output string) string {
	for _, line := range strings.Split(output, "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == "gateway:" && usableGateway(f[1]) {
			return f[1]
		}
	}
	return ""
}

func detectGateway() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	var parse func(string) string
	switch runtime.GOOS {
	case "windows":
		cmd = exec.CommandContext(ctx, "route.exe", "print", "-4")
		parse = parseWindowsGateway
	case "linux":
		cmd = exec.CommandContext(ctx, "ip", "-4", "route", "show", "default")
		parse = parseLinuxGateway
	case "darwin":
		cmd = exec.CommandContext(ctx, "route", "-n", "get", "default")
		parse = parseDarwinGateway
	default:
		return "", errors.New("detección automática no disponible en este sistema")
	}
	hideConsole(cmd)
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	ip := parse(string(output))
	if ip == "" {
		return "", errors.New("no se encontró una puerta de enlace IPv4")
	}
	return ip, nil
}

func defaultTargets() []Target {
	return []Target{{Name: gatewayName, AutoGateway: true}, {Name: "Cloudflare", IP: "1.1.1.1"}, {Name: "Google", IP: "8.8.8.8"}}
}

// Only migrate the exact default from v1.0. Preserve user-created targets.
func migrateTargets(targets []Target) []Target {
	for i := range targets {
		if targets[i].Name == "Router de fibra" && targets[i].IP == "192.168.1.1" && !targets[i].AutoGateway {
			targets[i] = Target{Name: gatewayName, AutoGateway: true}
		}
	}
	return targets
}
