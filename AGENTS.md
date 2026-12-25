# NetMonitor

NetMonitor es una aplicación de escritorio en Go (mínimo 1.22) y Fyne v2.6.3. Monitoriza destinos IPv4 mediante el `ping` del sistema, muestra latencia y cortes por destino y guarda cada sesión localmente en CSV. Windows 10/11 de 64 bits es el destino de distribución documentado.

## Dónde está el código

- `main.go` contiene el panel de Fyne, la edición y persistencia de destinos y el ciclo de inicio y detención de una sesión. Usa `fyne.Do` para actualizar la interfaz desde la goroutine de muestreo.
- `monitor.go` ejecuta e interpreta los pings, sondea los destinos en paralelo, calcula estadísticas y escribe el CSV. Mantén la distinción entre respuesta, pérdida y error de ejecución. Las estadísticas y el CSV cubren la sesión completa aunque cambie el intervalo visible.
- `gateway.go` detecta la puerta de enlace IPv4 con comandos propios de Windows, Linux y macOS. También define y migra los destinos predeterminados. Conserva los destinos personalizados al modificar la migración.
- `graph.go` representa las muestras en el intervalo visible, con escala independiente por destino. `process_windows.go` oculta la consola de los comandos del sistema y `process_other.go` proporciona la variante para las demás plataformas.
- `dashboard_test.go`, `gateway_test.go` y `monitor_test.go` cubren el panel, la puerta de enlace y la migración, la interpretación de pings, las estadísticas, el CSV y la gráfica. `README.md` documenta el uso y `licencias/` contiene las licencias de distribución.

## Pruebas y compilación

Desde la raíz, ejecuta primero la prueba más específica con `go test -tags ci -run '^TestNombre$' .`, sustituyendo `TestNombre` por la prueba correspondiente. La etiqueta `ci` permite probar Fyne sin la GUI nativa. Para cambios que afecten a varios componentes, usa `go test -tags ci ./...`.

La compilación nativa de Windows requiere GCC disponible en `PATH` o configurado mediante `CC`. Ejecuta desde PowerShell en la raíz:

```powershell
$env:CGO_ENABLED = '1'
New-Item -ItemType Directory -Force dist | Out-Null
go build -trimpath -ldflags='-H windowsgui' -o dist/NetMonitor.exe .
```

## Alcance de los cambios

- Haz el cambio mínimo y valida primero con la prueba más específica. Amplía la validación si esa prueba falla o si el cambio afecta a infraestructura compartida. Limita los cambios localizados a dos comandos de validación salvo que el cambio justifique más. Evita repetir comprobaciones aprobadas y ejecutar auditorías ajenas al cambio.
- Instala dependencias solo cuando hayan cambiado o falten. Si validar requiere instalar componentes del sistema o ampliar sustancialmente el alcance, informa del bloqueo.
- Limpia la caché o recompila desde cero solo si es necesario.
- Mantén fuera de Git los binarios de `dist/` y los CSV de sesiones. Evita archivos temporales en el repositorio y reporta por separado las mejoras ajenas a la tarea.
