# NetMonitor

NetMonitor es una aplicación de escritorio gratuita para diagnosticar cortes de red. Mide en paralelo la latencia y la pérdida de paquetes de la puerta de enlace y de otros destinos IPv4. Muestra gráficas en tiempo real y guarda un CSV por sesión. Funciona sin cuenta, suscripción ni telemetría.

## Vista previa

![NetMonitor en Windows con gráficas de latencia y estadísticas para tres destinos](docs/vista-previa-simulada.png)

*Captura de la aplicación durante una sesión de demostración con datos simulados.*

## Descargar y ejecutar

Cuando haya una versión publicada, descarga el paquete de tu plataforma desde [GitHub Releases](https://github.com/alejmendez/netmonitor/releases). Cada paquete incluye el ejecutable y las licencias de las dependencias.

| Plataforma | Paquete | Cómo abrirlo |
| --- | --- | --- |
| Windows 10/11 de 64 bits | `NetMonitor-windows-amd64.zip` | Descomprime el ZIP y abre `NetMonitor.exe`. |
| Linux de 64 bits | `NetMonitor-linux-amd64.tar.gz` | Extrae el paquete y ejecuta `./netmonitor` desde su carpeta. Compilado en Ubuntu 24.04. Requiere un entorno gráfico con OpenGL, `ping` e `ip`. |
| macOS con Apple Silicon | `NetMonitor-macos-arm64.tar.gz` | Extrae el paquete y ejecuta `./netmonitor` desde Terminal en su carpeta. Compilado en macOS 15. |

Si aún no hay una versión publicada, puedes [compilar desde el código fuente](#compilar-desde-el-código-fuente) o descargar un paquete de una ejecución completada en [GitHub Actions](https://github.com/alejmendez/netmonitor/actions/workflows/build.yml). Los ejecutables de Windows se distribuyen sin firma digital y los paquetes de macOS sin notarización.

## Iniciar una sesión

1. Abre NetMonitor y pulsa **Iniciar**.
2. Mantén el computador encendido, sin suspensión, y la aplicación abierta. El historial completo se registra en CSV aunque cambies el intervalo visible.
3. Pulsa **Detener** para finalizar. Usa **Copiar ruta CSV** para localizar el archivo y abrirlo en una hoja de cálculo.

## Destinos iniciales
- Puerta de enlace predeterminada: se detecta automáticamente en la tabla de rutas IPv4 del sistema al abrir la aplicación y cada vez que inicias una sesión. Si hay varias rutas con puerta de enlace, se selecciona la de menor métrica. En una VPN puede seleccionarse una puerta de enlace diferente.
- Cloudflare: 1.1.1.1.
- Google: 8.8.8.8.

Pulsa **Editar** junto a cualquier destino mientras el monitor está detenido para cambiar su nombre o IP, activar/desactivar la detección automática o guardar una dirección fija. Si no se detecta una puerta de enlace, conecta la red, vuelve a intentar iniciar o configura la IP manualmente.
La configuración se conserva entre ejecuciones. La actualización migra el destino predeterminado antiguo al nuevo modo automático y mantiene los demás destinos.
Para monitorizar el TP-Link 2 o el Huawei, identifica sus direcciones de administración reales y pulsa **Añadir destino** mientras el monitor está detenido. No se añade 192.168.3.1 por defecto porque está fuera de la subred 192.168.1.0/24 y puede no responder en modo puente. Una IP que nunca responde no permite diagnosticar caídas.

## Interpretar la gráfica
- Verde: respuesta ICMP, altura en milisegundos.
- Rojo: ping sin respuesta. No se grafica como latencia cero.
- Amarillo: error de ejecución de la prueba.
- La escala es independiente por destino; el rango visible se elige entre 1, 5, 15 y 60 minutos.
- La pérdida, media, máximo y cantidad de cortes se calculan desde el inicio de la sesión. Un corte comienza con el primer ping sin respuesta y termina cuando vuelve a responder. Las pruebas con error no se contabilizan como pérdidas.
- El muestreo intenta realizar una ronda por segundo, en paralelo; una ronda lenta puede tardar hasta unos 1,3 segundos más la sobrecarga. Los resultados llevan fecha y hora de inicio de ronda.
- El archivo CSV incluye fecha con zona horaria local, nombre, IP, estado, latencia y detalle. Se guarda en `%APPDATA%\NetMonitor\logs` (ruta típica en Windows). Se crea un archivo nuevo por cada sesión. El historial visible no se restaura al reiniciar; conserva los CSV para comparar sesiones.
- El estado ICMP de un destino no es garantía absoluta de disponibilidad de Internet: algunos equipos limitan o bloquean ping.

## Diagnóstico de los cortes
Si los pings a la puerta de enlace fallan a la vez que los externos, investiga la red local (Huawei, TP-Link, cableado, puerto Ethernet, router de fibra). Si la puerta de enlace permanece estable y ambos externos dejan de responder al mismo tiempo, investiga el router de fibra y el ISP. Si solo falla un destino externo, podría ser el destino o su ruta específica. Si el Huawei queda sin respuesta, comprueba que su IP realmente responde normalmente antes de interpretar los resultados.
Conserva los CSV para comparar horarios de corte. Puedes repetir la prueba conectando el mismo cable del TP-Link directamente al PC, sin pasar por el Huawei.

## Tecnologías

- **Go 1.22 o posterior** para el sondeo concurrente, las estadísticas y el registro de sesiones. `go.mod` y `go.sum` fijan las dependencias y permiten verificar su integridad.
- **Fyne v2.6.3** para la interfaz de escritorio y la configuración persistente. Las gráficas se dibujan con la biblioteca estándar de Go y se muestran en un lienzo de Fyne. La compilación nativa usa CGO para integrar las bibliotecas gráficas del sistema.
- **ICMP sobre IPv4** mediante el `ping` del sistema. La puerta de enlace se detecta consultando la tabla de rutas con `route.exe` en Windows, `ip` en Linux y `route` en macOS.
- **CSV local** generado con `encoding/csv`. La configuración y las mediciones se guardan en el equipo.
- **GitHub Actions** para probar, compilar y empaquetar en runners nativos de Windows, Linux y macOS, y publicar los paquetes al etiquetar una versión.

## Compilar desde el código fuente

Ejecuta los comandos desde la raíz del repositorio. Instala Go 1.22 o posterior y los [requisitos de Fyne para tu sistema](https://docs.fyne.io/started/quick/).

**Windows.** Con GCC en `PATH` o configurado en `CC`, ejecuta en PowerShell:

```powershell
$env:CGO_ENABLED = '1'
New-Item -ItemType Directory -Force dist | Out-Null
go build -trimpath -ldflags='-H windowsgui' -o dist/NetMonitor.exe .
```

**Linux y macOS.** Con las dependencias gráficas y el compilador C instalados, ejecuta:

```sh
mkdir -p dist
CGO_ENABLED=1 go build -trimpath -o dist/netmonitor .
```

Ejecuta `go test -tags ci ./...` para correr las pruebas sin abrir una ventana nativa.

## Publicar una versión

El flujo [Compilar NetMonitor](.github/workflows/build.yml) ejecuta las pruebas y genera paquetes en pushes a `main`, pull requests hacia `main` y ejecuciones manuales. Los paquetes se descargan desde la sección **Artifacts** de cada ejecución exitosa. Para publicar los tres paquetes en **Releases**, crea y sube una etiqueta `vX.Y.Z` sobre el commit que quieras distribuir. Por ejemplo:

```sh
git tag v1.1.0
git push origin v1.1.0
```

GitHub Actions crea la versión después de que las tres compilaciones y sus pruebas terminan correctamente.
