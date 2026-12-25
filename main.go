package main

import (
	"context"
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type hostView struct {
	target               Target
	stats                Stats
	samples              []Sample
	graph                *Graph
	status               *canvas.Text
	summary, scale, axis *widget.Label
	remove, edit         *widget.Button
	name                 *widget.Label
}

type dashboard struct {
	app                    fyne.App
	win                    fyne.Window
	hosts                  []*hostView
	list                   *fyne.Container
	start, stop, add, copy *widget.Button
	info, log              *widget.Label
	span                   time.Duration
	cancel                 context.CancelFunc
	running                bool
	logPath                string
	lastAt                 time.Time
	resolveGateway         func() (string, error)
}

var green = color.NRGBA{R: 56, G: 210, B: 165, A: 255}
var red = color.NRGBA{R: 255, G: 106, B: 125, A: 255}
var amber = color.NRGBA{R: 250, G: 193, B: 83, A: 255}
var neutral = color.NRGBA{R: 155, G: 170, B: 192, A: 255}

func main() {
	a := app.NewWithID("cl.loschanchos.netmonitor")
	a.Settings().SetTheme(theme.DarkTheme())
	w := a.NewWindow("NetMonitor · Monitor de red")
	w.Resize(fyne.NewSize(1100, 940))
	d := &dashboard{app: a, win: w, span: 5 * time.Minute, list: container.NewVBox()}
	d.build()
	w.SetOnClosed(func() {
		if d.cancel != nil {
			d.cancel()
		}
	})
	w.ShowAndRun()
}

func (d *dashboard) build() {
	d.start = widget.NewButtonWithIcon("Iniciar", theme.MediaPlayIcon(), d.begin)
	d.start.Importance = widget.HighImportance
	d.stop = widget.NewButtonWithIcon("Detener", theme.MediaStopIcon(), func() {
		if d.cancel != nil {
			d.cancel()
			d.stop.Disable()
			d.info.SetText("Deteniendo…")
		}
	})
	d.add = widget.NewButtonWithIcon("Añadir destino", theme.ContentAddIcon(), d.addTarget)
	d.copy = widget.NewButtonWithIcon("Copiar ruta CSV", theme.ContentCopyIcon(), func() {
		d.win.Clipboard().SetContent(d.logPath)
		d.info.SetText("Ruta del registro copiada al portapapeles.")
	})
	d.stop.Disable()
	d.copy.Disable()
	d.info = widget.NewLabel("Listo para monitorizar. Pulsa Iniciar.")
	d.log = widget.NewLabel("Cada sesión guarda automáticamente un archivo CSV local.")
	d.log.Truncation = fyne.TextTruncateEllipsis
	horizon := widget.NewSelect([]string{"1 min", "5 min", "15 min", "60 min"}, func(s string) {
		switch s {
		case "1 min":
			d.span = time.Minute
		case "15 min":
			d.span = 15 * time.Minute
		case "60 min":
			d.span = time.Hour
		default:
			d.span = 5 * time.Minute
		}
		d.refresh()
	})
	horizon.SetSelected("5 min")
	title := canvas.NewText("NetMonitor", color.White)
	title.TextSize = 28
	title.TextStyle = fyne.TextStyle{Bold: true}
	subtitle := widget.NewLabel("Disponibilidad y latencia · ICMP IPv4 · muestreo aprox. 1 s")
	top := container.NewVBox(container.NewBorder(nil, nil, container.NewVBox(title, subtitle), nil, container.NewHBox()), container.NewHBox(d.start, d.stop, d.add, widget.NewLabel("Historial visible"), horizon), d.info, widget.NewSeparator())
	legend := container.NewHBox(coloredText("● Respuesta", green), coloredText("■ Pérdida", red), coloredText("■ Error de prueba", amber), widget.NewLabel("  Escala vertical en ms · CSV sin límite de historial"))
	bottom := container.NewVBox(widget.NewSeparator(), legend, container.NewBorder(nil, nil, nil, d.copy, d.log))
	d.win.SetContent(container.NewPadded(container.NewBorder(top, bottom, nil, nil, container.NewVScroll(d.list))))
	if d.resolveGateway == nil {
		d.resolveGateway = detectGateway
	}
	defaults := defaultTargets()
	var targets []Target
	if err := json.Unmarshal([]byte(d.app.Preferences().String("targets")), &targets); err != nil || targets == nil {
		targets = defaults
	} else if d.app.Preferences().Int("targetSchema") < 2 {
		targets = migrateTargets(targets)
	}
	for _, t := range targets {
		if (t.AutoGateway || validIP(t.IP)) && len(d.hosts) < 16 {
			d.appendHost(t)
		}
	}
	if err := d.refreshGateway(); err != nil {
		d.info.SetText("No se detectó la puerta de enlace. Revisa la conexión o edita el destino.")
	}
	d.saveTargets()
	d.refresh()
}

func coloredText(s string, c color.Color) *canvas.Text {
	t := canvas.NewText(s, c)
	t.TextStyle = fyne.TextStyle{Bold: true}
	return t
}

func (d *dashboard) appendHost(target Target) {
	h := &hostView{target: target, graph: newGraph()}
	h.status = coloredText("●  En espera", neutral)
	h.summary = widget.NewLabel("Esperando la primera medición")
	h.scale = widget.NewLabel("0–10 ms")
	h.axis = widget.NewLabel("Sin datos")
	h.remove = widget.NewButtonWithIcon("", theme.DeleteIcon(), func() { d.removeTarget(h) })
	h.remove.Importance = widget.LowImportance
	h.name = widget.NewLabelWithStyle(targetLabel(target), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	h.edit = widget.NewButton("Editar", func() { d.targetForm(h) })
	h.edit.Importance = widget.LowImportance
	header := container.NewBorder(nil, nil, nil, container.NewHBox(h.status, h.edit, h.remove), h.name)
	chartHeader := container.NewBorder(nil, nil, h.scale, nil, h.summary)
	card := widget.NewCard("", "", container.NewVBox(header, chartHeader, h.graph.Raster, h.axis))
	d.list.Add(card)
	d.hosts = append(d.hosts, h)
}
func (d *dashboard) removeTarget(h *hostView) {
	if d.running {
		return
	}
	for i, v := range d.hosts {
		if v == h {
			d.hosts = append(d.hosts[:i], d.hosts[i+1:]...)
			d.list.Remove(d.list.Objects[i])
			break
		}
	}
	d.saveTargets()
}
func (d *dashboard) saveTargets() {
	t := make([]Target, len(d.hosts))
	for i, h := range d.hosts {
		t[i] = h.target
	}
	b, _ := json.Marshal(t)
	d.app.Preferences().SetString("targets", string(b))
	d.app.Preferences().SetInt("targetSchema", 2)
}
func targetLabel(t Target) string {
	ip := t.IP
	if ip == "" {
		ip = "Sin detectar"
	}
	if t.AutoGateway {
		ip += " (automática)"
	}
	return t.Name + "   ·   " + ip
}

func (d *dashboard) refreshGateway() error {
	for _, h := range d.hosts {
		if !h.target.AutoGateway {
			continue
		}
		ip, err := d.resolveGateway()
		if err != nil || !usableGateway(ip) {
			h.target.IP = ""
			h.name.SetText(targetLabel(h.target))
			if err != nil {
				return err
			}
			return fmt.Errorf("no se encontró una puerta de enlace válida")
		}
		h.target.IP = ip
		h.name.SetText(targetLabel(h.target))
	}
	return nil
}

func (d *dashboard) addTarget() {
	if len(d.hosts) >= 16 {
		dialog.ShowInformation("Límite", "Puedes monitorizar hasta 16 destinos.", d.win)
		return
	}
	d.targetForm(nil)
}

func (d *dashboard) targetForm(h *hostView) {
	if d.running {
		return
	}
	name, ip := widget.NewEntry(), widget.NewEntry()
	name.SetPlaceHolder("TP-Link 2")
	ip.SetPlaceHolder("192.168.1.20")
	automatic := widget.NewCheck("Detectar puerta de enlace del sistema", func(v bool) {
		if v {
			ip.Disable()
		} else {
			ip.Enable()
		}
	})
	title, action := "Añadir destino", "Añadir"
	if h != nil {
		title, action = "Editar destino", "Guardar"
		name.SetText(h.target.Name)
		ip.SetText(h.target.IP)
		automatic.SetChecked(h.target.AutoGateway)
	}
	form := dialog.NewForm(title, action, "Cancelar", []*widget.FormItem{
		widget.NewFormItem("Nombre", name),
		widget.NewFormItem("Modo", automatic),
		widget.NewFormItem("IPv4", ip),
	}, func(confirmed bool) {
		if !confirmed || d.running {
			return
		}
		addr, label := strings.TrimSpace(ip.Text), strings.TrimSpace(name.Text)
		auto := automatic.Checked
		if auto {
			var err error
			addr, err = d.resolveGateway()
			if err != nil {
				addr = ""
			}
		} else if !validIP(addr) {
			dialog.ShowError(fmt.Errorf("introduce una dirección IPv4 válida"), d.win)
			return
		}
		for _, existing := range d.hosts {
			if existing == h {
				continue
			}
			if (auto && existing.target.AutoGateway) || (!auto && existing.target.IP == addr) {
				dialog.ShowInformation("Destino duplicado", "Ese destino ya está en la lista.", d.win)
				return
			}
		}
		if label == "" {
			if auto {
				label = gatewayName
			} else {
				label = addr
			}
		}
		target := Target{Name: label, IP: addr, AutoGateway: auto}
		if h == nil {
			d.appendHost(target)
		} else {
			if h.target != target {
				h.target = target
				h.samples = nil
				h.stats = Stats{}
				h.status.Text = "●  En espera"
				h.status.Color = neutral
				h.status.Refresh()
				h.name.SetText(targetLabel(target))
			}
		}
		d.saveTargets()
		d.refresh()
		if auto && addr == "" {
			d.info.SetText("Puerta de enlace sin detectar; se reintentará al iniciar.")
		}
	}, d.win)
	form.Resize(fyne.NewSize(510, 240))
	form.Show()
}

func (d *dashboard) setRunning(value bool) {
	d.running = value
	if value {
		d.start.Disable()
		d.add.Disable()
		d.stop.Enable()
	} else {
		d.start.Enable()
		d.add.Enable()
		d.stop.Disable()
	}
	for _, h := range d.hosts {
		if value {
			h.remove.Disable()
			h.edit.Disable()
		} else {
			h.remove.Enable()
			h.edit.Enable()
		}
	}
}
func (d *dashboard) begin() {
	if d.running {
		return
	}
	if len(d.hosts) == 0 {
		dialog.ShowInformation("Sin destinos", "Añade al menos una dirección IP.", d.win)
		return
	}
	if err := d.refreshGateway(); err != nil {
		dialog.ShowInformation("Puerta de enlace no detectada", "Comprueba la conexión o edita el destino para usar una IP manual.", d.win)
		return
	}
	d.saveTargets()
	if _, err := exec.LookPath("ping"); err != nil {
		dialog.ShowError(fmt.Errorf("no se encontró el comando del sistema ping: %w", err), d.win)
		return
	}
	base, err := os.UserConfigDir()
	if err != nil {
		dialog.ShowError(err, d.win)
		return
	}
	dir := filepath.Join(base, "NetMonitor", "logs")
	if err = os.MkdirAll(dir, 0700); err != nil {
		dialog.ShowError(err, d.win)
		return
	}
	file, err := os.CreateTemp(dir, "monitor-"+time.Now().Format("20060102-150405")+"-*.csv")
	if err != nil {
		dialog.ShowError(err, d.win)
		return
	}
	logger, err := newLogger(file)
	if err != nil {
		file.Close()
		dialog.ShowError(err, d.win)
		return
	}
	d.logPath = file.Name()
	d.log.SetText("CSV: " + d.logPath)
	d.copy.Enable()
	d.lastAt = time.Now()
	targets := make([]Target, len(d.hosts))
	for i, h := range d.hosts {
		targets[i] = h.target
		h.stats = Stats{}
		h.samples = nil
		h.status.Text = "●  En espera"
		h.status.Color = neutral
		h.status.Refresh()
	}
	d.refresh()
	ctx, cancel := context.WithCancel(context.Background())
	d.cancel = cancel
	d.setRunning(true)
	d.info.SetText("Monitorizando " + fmt.Sprint(len(targets)) + " destinos · registro automático activo")
	go d.run(ctx, file, logger, targets)
}
func (d *dashboard) run(ctx context.Context, file *os.File, logger *Logger, targets []Target) {
	var runErr error
	defer func() {
		if err := file.Close(); runErr == nil && err != nil {
			runErr = err
		}
		fyne.Do(func() {
			d.setRunning(false)
			d.cancel = nil
			if runErr != nil {
				d.info.SetText("Monitor detenido: error al guardar CSV")
				dialog.ShowError(runErr, d.win)
			} else {
				d.info.SetText("Monitor detenido. Puedes consultar el CSV o iniciar otra sesión.")
			}
		})
	}()
	for {
		t0 := time.Now()
		samples := probeRound(ctx, targets, t0)
		if ctx.Err() != nil {
			return
		}
		if err := logger.WriteRound(targets, samples); err != nil {
			runErr = err
			return
		}
		fyne.Do(func() { d.apply(samples, t0) })
		wait := time.Second - time.Since(t0)
		if wait < 0 {
			wait = 0
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
func (d *dashboard) apply(samples []Sample, at time.Time) {
	d.lastAt = at
	for i, s := range samples {
		h := d.hosts[i]
		h.stats.Add(s)
		h.samples = append(h.samples, s)
		// Keep at most one hour in memory; full-resolution history lives in CSV.
		cutoff := at.Add(-time.Hour)
		k := 0
		for k < len(h.samples) && h.samples[k].At.Before(cutoff) {
			k++
		}
		if k > 0 {
			h.samples = h.samples[k:]
		}
		switch s.State {
		case ok:
			h.status.Text = fmt.Sprintf("●  %.1f ms", s.MS)
			h.status.Color = green
		case lost:
			h.status.Text = fmt.Sprintf("●  SIN RESPUESTA · %ds", int(at.Sub(h.stats.DownSince).Seconds())+1)
			h.status.Color = red
		default:
			h.status.Text = "●  ERROR DE PRUEBA"
			h.status.Color = amber
		}
		h.status.Refresh()
	}
	d.refresh()
}
func (d *dashboard) refresh() {
	end := d.lastAt
	if end.IsZero() {
		end = time.Now()
	}
	for _, h := range d.hosts {
		top := h.graph.Update(h.samples, end, d.span)
		h.scale.SetText(fmt.Sprintf("0–%.0f ms", top))
		h.summary.SetText(describe(h.stats))
		h.axis.SetText(fmt.Sprintf("%s   →   %s", end.Add(-d.span).Format("15:04:05"), end.Format("15:04:05")))
	}
}
