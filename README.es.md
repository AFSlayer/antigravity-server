<div align="center">

# Antigravity Server

Una segunda puerta de entrada a tu propio Antigravity.  
Arregla la interfaz web móvil, mantiene la interfaz fuera del relay de Google y funciona solo en un Linux barato.

[![release](https://img.shields.io/github/v/release/AFSlayer/antigravity-server?style=flat-square&color=4f7cff)](https://github.com/AFSlayer/antigravity-server/releases/latest)
[![ci](https://img.shields.io/github/actions/workflow/status/AFSlayer/antigravity-server/ci.yml?branch=main&style=flat-square)](https://github.com/AFSlayer/antigravity-server/actions/workflows/ci.yml)
[![license](https://img.shields.io/badge/license-Apache--2.0-blue?style=flat-square)](LICENSE)

| Remoto oficial | El mismo servidor, vía `agy-server` |
| :---: | :---: |
| <img src="docs/assets/compare-official.png" width="380" alt="La lista de conversaciones en un móvil a través del puente remoto oficial" /> | <img src="docs/assets/compare-agy.png" width="380" alt="La misma lista vía agy-server, con botón de nueva conversación en cada proyecto y menú kebab en cada fila" /> |
| Sin `+` en los proyectos. Sin `⋮` en las conversaciones. | Nueva conversación por proyecto y eliminar / renombrar / fijar / archivar por fila. |

<sub>Una máquina Linux headless, dos puertas de entrada, capturadas con minutos de diferencia.</sub>

[English](README.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md) · [日本語](README.ja.md) · [Português](README.pt-BR.md)

</div>

---

## ¿Por qué Antigravity Server? (vs Puente Remoto Oficial)

Google ya ofrece un puente remoto oficial en `antigravity.google.com`: inicia sesión con la misma cuenta y llegas a todas tus máquinas que estén ejecutando Antigravity con el acceso remoto habilitado. **Llegar a tu propio agente desde el móvil ya no es algo que este proyecto tenga que aportar** — y un servidor Linux headless también aparece en esa lista.

Lo que el puente oficial entrega a tu móvil es el bundle web de escritorio, sin cambios. Ahí está el valor de `agy-server`: se coloca delante del mismo núcleo de Antigravity como una **segunda puerta directa** y reescribe ese bundle de salida para que una pantalla táctil pueda usarlo de verdad.

Ambos no son excluyentes. `agy-server` solo activa el mismo ajuste `remoteControlEnabled` que usa el puente oficial, así que una misma máquina sirve las dos vías — usa la dirección que te convenga.

| | Remoto oficial (`antigravity.google.com`) | Antigravity Server (`agy-server`) |
| :--- | :--- | :--- |
| **Interfaz web móvil** | El bundle de escritorio tal cual | **Más de 100 parches en tiempo de ejecución** para táctil |
| **Control de conversaciones** | Sin eliminar, fijar ni archivar en móvil | **Eliminar, Renombrar, Fijar y Archivar** desde el menú kebab y la barra de título |
| **Navegación de proyectos** | Sin botón `(+)`; se cambia desde el input inferior | **Botón `(+)` restaurado** en la cabecera de proyectos |
| **Acciones de mensaje** | Deshacer y Copiar ocultos tras el hover | **Deshacer (`↶`) y Copiar (`📋`)** siempre visibles al tacto |
| **Teclado en iOS e interacción** | Queda hueco en el Safe Area; saltos de viewport al enfocar; fallo de composición IME al pulsar Enter | Fija la barra superior, colapsa el Safe Area, adapta la altura, estabiliza modales de preguntas y protege la composición IME/retorno de carro nativo |
| **Subida de archivos** | Límite de 1MB por RPC de texto | **Subida por fragmentos** para logs, HARs y datasets grandes |
| **Ruta de conexión** | Retransmitida por los servidores de Google | **Directa** — tu propio dominio, LAN o VPN |
| **Reconexión tras reinicio** | El reinicio del servidor invalida el token CSRF, requiriendo recargar la página manualmente | **Reconexión automática sin recarga** — Token CSRF persistente y traducción gRPC status 14 restauran la sesión automáticamente |
| **Mantenimiento de memoria** | La memoria se acumula indefinidamente (~4GB+) en sesiones largas | **Reinicio diario en inactividad** — Reinicia el servidor en periodos de inactividad sin interrumpir el trabajo activo |
| **Acceso sin cuenta de Google** | Imposible — la cuenta es la puerta | Tu propia contraseña (PBKDF2), sesiones y límite de intentos |

---

## Inicio Rápido

### Opción 1: Servidor Linux / VPS en la Nube (Recomendado)

Ejecuta Antigravity en una instancia Linux headless (Oracle Cloud Free Tier, AWS, DigitalOcean o servidor local):

```bash
curl -fsSL https://raw.githubusercontent.com/AFSlayer/antigravity-server/main/scripts/install.sh | bash
```

El instalador:
1. Solicita tu dominio (ej. `agy.example.com`) y directorio de trabajo.
2. Descarga `language_server` directamente desde el bucket oficial de Google (`storage.googleapis.com`).
3. Configura Caddy para HTTPS automático, crea un servicio systemd y define la contraseña de acceso.

#### Autenticación con Google
Al acceder al servidor por primera vez:
- **Inicio de sesión directo en la Web**: Abre la interfaz, ve a **Settings** y completa el inicio de sesión de Google directamente en tu navegador.
- **O copiar token existente (Opcional)**: Si ya iniciaste sesión en tu escritorio:
  ```bash
  scp ~/.gemini/jetski-standalone-oauth-token user@tu-servidor:~/.gemini/
  ```

---

### Compañero de Escritorio: ya no funciona

> [!WARNING]
> **El modo compañero de escritorio ya no funciona.** Desde la 2.34.0, la aplicación de escritorio de Antigravity no comparte con otros programas el token de acceso de su servidor de lenguaje y se actualiza sola, así que `agy-server` no puede conectarse y la interfaz web queda en blanco. Consulta [#98](https://github.com/AFSlayer/antigravity-server/issues/98).
>
> Para usar desde el móvil el Antigravity de tu escritorio, usa el acceso remoto oficial de Google en `antigravity.google.com`. Si quieres los parches móviles, ejecuta `agy-server` en un servidor como en la Opción 1.

---

## Configuración PWA Móvil (Añadir a Pantalla de Inicio)

Antigravity Server soporta el estándar Progressive Web App (PWA). Al añadirlo a la pantalla de inicio, se abre en **pantalla completa sin barra de direcciones**:

- **iOS (Safari)**: Pulsa **Compartir (`⎋`)** → Selecciona **Añadir a pantalla de inicio**.
- **Android (Chrome)**: Pulsa **Menú (`⋮`)** → Selecciona **Instalar aplicación** o **Añadir a pantalla principal**.

En Android, Chrome solo lo instala como aplicación si el servidor se abre por HTTPS. Un acceso directo añadido antes de la v0.2.81 se sigue abriendo con la barra de direcciones: elimínalo e instálalo de nuevo.

> [!TIP]
> Ejecutarlo como PWA asegura que el parche de **ajuste a 0px del teclado virtual** funcione con total fluidez.

---

## Características Principales

### ⚡ Parches de Experiencia Móvil
- **Controles Táctiles**: Botones Deshacer (`↶`) y Copiar (`📋`) permanentemente visibles.
- **Gestión Completa de Chats**: Elimina conversaciones desde la barra superior y fija o archiva desde el menú desplegable.
- **Seguimiento Preciso de Teclado**: Fija la barra de navegación superior, colapsa el Safe Area a 0px y adapta la altura de la conversación.
- **Anclaje de Desplazamiento y Protección Superior**: Evita tormentas de peticiones infinitas al subir para ver mensajes antiguos en chats largos y preserva la posición del scroll.

<div align="center">
<img src="docs/assets/demo.gif" width="320" alt="La interfaz web móvil con parches, en un navegador de móvil" />
</div>

---

### 📁 Subida de Archivos Grandes por Streaming
Supera el límite de 1MB de Antigravity transmitiendo archivos pesados directamente al espacio de trabajo:

<div align="center">
<img src="docs/assets/upload.gif" width="560" alt="Demostración de subida por streaming" />
</div>

---

### 🖥️ Interfaz Web para Escritorio y Tablet
Disfruta de una experiencia fluida tanto en móviles como en navegadores de sobremesa:

<div align="center">
<img src="docs/assets/desktop.png" width="700" alt="Antigravity Web UI en navegador de escritorio" />
</div>

---

### 🔄 Actualizaciones Automáticas sin Caídas y Mantenimiento Diario de Memoria
En servidores Linux headless, `agy-server` incluye un servicio de actualización automática:
- Comprueba diariamente las nuevas versiones oficiales de `language_server`.
- Reemplaza el binario de forma atómica sin interrumpir el servicio.
- **Reinicio diario en inactividad (Daily Idle Restart)**: Cuando está actualizado, reinicia periódicamente `language_server` durante periodos de inactividad (cero streams activos y más de 15 minutos sin tráfico) para recuperar la memoria acumulada. Si se detecta uso activo, el reinicio se pospone de forma segura cada 10 minutos.
- Comprobación manual: ejecuta `agy-server update`.

---

### 🔁 Reconexión Automática sin Recarga y Persistencia de Sesión
Cuando el servidor de lenguaje se reinicia (por actualizaciones o reinicios de servicio) o la conexión cae brevemente:
- **Token CSRF Persistente**: Mantiene el mismo token de autenticación tras los reinicios, evitando el rechazo de sesiones activas.
- **Traducción de Protocolo gRPC-Web**: Traduce las caídas temporales a `grpc-status: 14` (Unavailable) en lugar de un error HTTP 502 HTML, permitiendo que el flujo de estado nativo de Antigravity se reconecte automáticamente en segundos sin recargar la pestaña del navegador.
- **Cierre Automático de Banners de Desconexión**: Oculta automáticamente el aviso "Lost connection" tan pronto como se verifica que la comunicación con el servidor está restablecida.
- **Guardián contra Bloqueo del Spinner**: Detecta si WebKit móvil se queda colgado en un flujo HTTP/2 multiplexado y recupera la conexión tras 30 segundos sin tráfico fetch ni WebSocket, evitando spinners infinitos sin interrumpir descargas pesadas.
- **Transporte RPC por WebSocket**: Envía las RPC de conversación y Cascade por la conexión `/connect-websocket` que el paquete ya incluye, en lugar de usar streaming con fetch. iOS Safari detiene a menudo los flujos fetch a mitad de respuesta, lo que dejaba vacía la lista de conversaciones o un spinner girando sin fin. No hay vuelta automática a fetch. Para desactivarlo en todos los clientes, inicia el servidor con `--disable-patch websocket-transport-default` o define `AGY_DISABLE_PATCHES=websocket-transport-default`. Para una sola carga, abre la página con `?useWebSocket=false`.
- **Conexión WebSocket más rápida**: `agy-server` termina por sí mismo la conexión `/connect-websocket` y comprime lo que envía al navegador, porque el servidor de lenguaje manda la lista inicial de conversaciones como JSON sin comprimir, varias veces más grande que los mismos datos por fetch. La página también abre esa conexión desde la cabecera del documento mientras el paquete aún carga, y la comprobación de vida del paquete espera 30 segundos la respuesta al ping en lugar de 2, de modo que un enlace móvil lento ya no se corta a mitad de la transferencia ni obliga a descargar todo de nuevo. El paquete parcheado se prepara en segundo plano al arrancar para que la primera carga no tenga que esperarlo. Para volver al paso directo del upgrade, inicia el servidor con `AGY_WS_RELAY=off` (también acepta `0`, `false`, `no`) o pasa `--no-ws-relay`. (La conexión anticipada y la relajación de liveness siguen activas; para desactivar el transporte WebSocket por completo, usa `--disable-patch websocket-transport-default`.)

---

### 📝 Editor Integrado de Reglas y Habilidades
Gestione las instrucciones de su agente (`~/.gemini/GEMINI.md`, `~/.gemini/config/skills/`) y reglas de proyecto directamente desde la interfaz web:
- Vaya a **Settings → Customizations**.
- Haga clic en el botón **Edit** junto a las reglas o habilidades para abrir el editor en línea.
- Haga clic en **Save** para guardar de forma atómica en el sistema de archivos del host con efecto inmediato.

---

### 🧩 Plugins personalizados
Cargue su propio JavaScript o CSS en la interfaz web, para un tema, una fuente o un pequeño ajuste, en cualquier dispositivo, incluida la app de pantalla de inicio del iPhone, donde no funcionan las extensiones del navegador:
- Abra **Settings → Appearance → Custom Plugins** y pulse **Choose file** para elegir un archivo `.js` o `.css` del servidor. También puede escribir su ruta.
- El plugin queda vinculado a ese archivo: edítelo y recargue para ver el cambio. Si el archivo desaparece, se usa la copia guardada en `~/.agy-remote/custom-plugins/`.
- Un archivo que el agente puede modificar se copia sin vincularlo: uno dentro de la carpeta de trabajo de agy-server, que fija `--workspace-root` y por defecto es `~/antigravity/workspace`, o dentro de las carpetas propias del agente `~/.gemini`, `~/.agents` y `~/.agent`, donde guarda sus notas y archivos temporales. Añádalo de nuevo para recoger un cambio. Otras carpetas donde trabaja el agente, como una abierta solo en una conversación, no están cubiertas, así que no guarde plugins en ellas.
- Un plugin de script puede ejecutarse antes de que la app dibuje nada, así que haga que espere a los elementos que cambia.
- Los plugins son los mismos para todos los dispositivos con sesión en el servidor. Desactívelos o quítelos en la misma sección; los cambios se aplican al recargar.
- Si un plugin rompe la página, ábrala con `?agy-safe=1` para no cargar ninguno y luego desactívelo. La app de pantalla de inicio del iPhone no tiene barra de direcciones, así que abra la dirección con `?agy-safe=1` en Safari; la app recoge el cambio al recargar. Sin la interfaz web, inicie el servidor con `--disable-patch custom-plugins-loader` o quite el nombre del plugin de `enabled` en `~/.agy-remote/custom-plugins/state.json`.

> [!CAUTION]
> Un plugin se ejecuta en todos los navegadores con sesión en el servidor, con el mismo acceso que la interfaz web, que alcanza al agente y su terminal. Añada solo archivos de confianza.

> [!NOTE]
> No son los plugins de agente de Antigravity ni sus UI Plugins de Customizations. Las extensiones creadas para la app de escritorio, como agy-powertools, no son compatibles: lo que necesita el proceso auxiliar de la app de escritorio o la depuración de Chrome, como el cambio de cuenta, los paneles de uso o los proxies, no funciona a través de `agy-server`.

---

## Configuración de Proxy Inverso (Caddy / Nginx)

Para permitir streaming en tiempo real (SSE), WebSockets y subidas pesadas, desactiva el almacenamiento en búfer y deja pasar las actualizaciones a WebSocket. Las RPC principales de conversación de la interfaz web viajan por `/connect-websocket`, por lo que el proxy inverso debe permitir las actualizaciones a WebSocket. `agy-server` rechaza los handshakes WebSocket cuyo `Origin` no coincide con el `Host` o `X-Forwarded-Host` reenviado, así que conserva esa cabecera. Si no puedes habilitar las actualizaciones, inicia el servidor con `--disable-patch websocket-transport-default`:

### Caddy
```caddyfile
agy.example.com {
    encode zstd gzip

    reverse_proxy 127.0.0.1:8765 {
        flush_interval -1
    }
}
```

### Nginx
```nginx
server {
    listen 443 ssl http2;
    server_name agy.example.com;

    client_max_body_size 0;

    location / {
        proxy_pass http://127.0.0.1:8765;
        proxy_http_version 1.1;

        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";

        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 86400s;

        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

> [!IMPORTANT]
> Configura `--trusted-proxies 127.0.0.1/32` (o la variable `AGY_TRUSTED_PROXIES=127.0.0.1/32`) para que la protección contra fuerza bruta identifique la IP real del cliente.

---

## Parches de Experiencia Móvil (UX)

El paquete web servido por Antigravity —ya sea a través del puente remoto oficial o mediante `agy-server`— está diseñado exclusivamente para escritorio. `agy-server` lo reescribe dinámicamente al vuelo. El registro en [`internal/patches/registry.go`](internal/patches/registry.go) incluye más de 100 parches dedicados a experiencia táctil, cargas, navegación, inicio de sesión, estabilidad de conexión e invalidación de caché. Ejemplos destacados:

| Categoría | Comportamiento del Paquete de Escritorio | Parche de agy-server |
| :--- | :--- | :--- |
| **Navegación** | Botón de nuevo proyecto `(+)` omitido en pantallas móviles | Restaura el botón `(+)` Nueva Conversación junto a cada proyecto |
| **Ajustes y Personalización** | Pestaña Customizations eliminada del modal Settings en el paquete web; inaccesible en móvil sin barra lateral | Conserva la pestaña Customizations dentro del modal Settings en móvil y escritorio |
| **Gestión de Conversaciones** | Sin opciones de eliminar, fijar o archivar en táctil | Añade Eliminar, Fijar y Archivar al menú kebab `⋮` y a la barra de título |
| **Acciones de Mensaje** | Botones de deshacer y copiar ocultos tras estados hover | Muestra permanentemente los botones Deshacer (`↶`) 및 Copiar (`📋`) en táctil |
| **Teclado Virtual y Desplazamiento** | Rebote de viewport y espacios en blanco en iOS Safari; desplazamiento superior en chats largos dispara tormentas de peticiones | Seguimiento dinámico de visualViewport, colapso de Safe Area a 0px, fijación de layout, anclaje de desplazamiento CSS y guardián contra tormentas de peticiones |
| **Carga de Archivos** | Límite RPC de 1MB falla con logs o datasets grandes | Transmite archivos asíncronamente al disco mediante endpoint de streaming por fragmentos |
| **Respuesta Táctil** | Retardo de pulsación de 300ms y zoom por doble toque | Configura `touch-action: manipulation` para una respuesta táctil instantánea |
| **Estabilidad de Conexión** | Banner "Lost connection" visible tras reconexión exitosa; iOS Safari detiene flujos fetch a mitad de respuesta y deja listas vacías o spinners girando | Usa por defecto el transporte RPC por WebSocket incluido en el paquete, oculta avisos obsoletos de desconexión tras verificar conectividad y recupera spinners bloqueados (>30s sin tráfico de red) mediante guardián |
| **Entrada de Texto** | Enter en móvil envía mensaje o rompe composición IME; navegación por teclado salta al inicio con comandos slash | Mantiene salto de línea nativo, protege composición IME, restaura navegación al inicio de línea (Cmd+Izquierda / Inicio) y por palabras (Ctrl+Izquierda), envía con Cmd/Ctrl+Enter |
| **Selección de Modelo** | Tocar un modelo cierra el menú inmediatamente | Abre correctamente el submenú de nivel de razonamiento (reasoning effort) |
| **Ventana de contexto** | Antes de la 2.38 no hay indicador de contexto en el acceso remoto: hasta la 2.29 está detrás de una flag de Google, y de la 2.30 a la 2.37 el paquete web no lo incluye y oculta el ajuste "Context and Quota Indicator" | De la 2.30 a la 2.37, muestra un anillo con el porcentaje junto al botón de enviar; al tocarlo muestra los tokens usados por el prompt del sistema, las herramientas y la conversación, y el espacio libre. Activado por defecto, con su interruptor arriba de Ajustes > Appearance. Desde la 2.38 el indicador viene integrado en Antigravity y estos parches no se aplican, como se explica abajo |

<p align="center"><img src="docs/assets/context-indicator.png" width="380" alt="El indicador de contexto junto al botón de enviar en un teléfono, abierto: 123,3K de 256K tokens usados, con prompt del sistema, herramientas, mensajes y espacio libre" /></p>

Las cifras son la estimación del propio servidor de lenguaje en la última llamada al modelo, así que el indicador aparece cuando la conversación ha recibido una respuesta y se actualiza con cada una. De la 2.30 a la 2.37, para ocultarlo, desactiva **Ajustes > Appearance > Context and Quota Indicator**; la elección se guarda en el navegador.

Desde la 2.38 Antigravity dibuja el indicador en el mismo lugar. Al tocarlo muestra las instrucciones y herramientas, la conversación, el espacio libre y tu cuota de modelos. Está apagado hasta que activas **Ajustes > Appearance > Advanced Settings > Context and quota indicator**, y la elección se guarda en el servidor para todos los navegadores.

Ejecute `agy-server doctor` para verificar la integridad de todos los parches aplicados a su instalación.

---

## Comandos CLI

```
agy-server                      Modo compañero de escritorio, que ya no funciona
agy-server serve                Ejecuta como demonio en servidor headless
agy-server update               Comprueba y actualiza language_server a la última versión
agy-server doctor               Diagnostica el estado del sistema y parches
agy-server passwd [password]    Establece o cambia la contraseña web
agy-server sessions [revoke]    Lista sesiones activas o cierra sesión en todos los dispositivos
agy-server config [flags]       Gestiona la configuración en config.json
```

---

## Seguridad

- **Protección por contraseña**: Las contraseñas se procesan con PBKDF2-SHA256 (200.000 iteraciones).
- **Tokens de sesión**: Tokens criptográficos aleatorios de 256 bits; solo se almacenan los hashes SHA-256 en disco.
- **Normalización y persistencia de CSRF**: Se almacena con permisos restringidos del propietario (`0600`) y se inyecta de forma transparente a través del proxy para evitar rechazos de sesiones activas tras reinicios.
- **Protección contra fuerza bruta**: 5 intentos fallidos de inicio de sesión provocan el bloqueo temporal de la IP (de 5 a 30 minutos).
- **Aislamiento de subidas**: La subida de archivos se limita estrictamente al directorio de proyecto configurado; los intentos de path traversal (`../`) son rechazados.
- **Proxies de confianza**: Configure `--trusted-proxies` al operar tras Nginx, Caddy o Cloudflare para evitar la falsificación de cabeceras.
- **UIs de sidecars y relés de localhost**: Las UIs de sidecars, como el tablero de Swarm, se sirven en `/__agy/sidecar/` dentro de un sandbox de origen opaco, y `/__agy/api/loopback-fetch` y `/__agy/api/oauth-callback` retransmiten vistas previas de localhost y redirecciones OAuth. Las tres rutas requieren iniciar sesión. Sus límites están en [SECURITY.md](SECURITY.md).

---

## Licencia

[Apache-2.0](LICENSE). No afiliado ni respaldado por Google. Consulta [DISCLAIMER.md](DISCLAIMER.md).
