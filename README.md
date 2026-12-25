# NetMonitor v1.1 — Monitor de red
Aplicación de escritorio gratuita, escrita en Go y Fyne. Sin cuenta, servicios externos propios, suscripción ni límite de tiempo de uso.

## Ejecutar en Windows 10/11 (64 bits)
1. Extrae el ZIP completo. Abre `dist/NetMonitor.exe`.
2. Pulsa **Iniciar**. No requiere instalar Go ni ejecutar como administrador.
3. Deja el computador encendido (sin suspensión) y la aplicación abierta. El historial completo se registra automáticamente en CSV, incluso si cambias el intervalo visible.
4. Pulsa **Detener** para finalizar la sesión. **Copiar ruta CSV** permite pegar la ruta en el Explorador de archivos de Windows o Excel.

El ejecutable no está firmado digitalmente. Si tu política de seguridad no permite ejecutarlo, puedes revisar y compilar el código fuente incluido. No desactives la protección del sistema para ejecutarlo.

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

## Compilar desde código
El proyecto está en la raíz de la carpeta `netmonitor/`, con dependencias fijadas en go.mod/go.sum. La carpeta está preparada para Git: los ejecutables y CSV están excluidos por .gitignore.
Requiere Go 1.22+ y compilador C para Fyne. En Windows, instala MSYS2 desde https://www.msys2.org/ y sigue la guía https://docs.fyne.io/started/quick/ para disponer de GCC en PATH. Desde PowerShell (con el compilador disponible):

```powershell
cd C:\alejmendez\dev\go\netmonitor
$env:CGO_ENABLED="1"
New-Item -ItemType Directory -Force dist | Out-Null
go build -trimpath -ldflags="-H windowsgui" -o dist/NetMonitor.exe .
```

Pruebas sin GUI nativa: `go test -tags ci ./...`.

La aplicación emplea el comando ping incluido en el sistema operativo. Todas las mediciones y archivos se conservan localmente; no se envían a ningún servicio de telemetría.
