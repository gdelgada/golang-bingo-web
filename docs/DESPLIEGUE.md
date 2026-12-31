# Guía de despliegue

Elige según quién va a jugar:

| Situación | Opción |
| --- | --- |
| Todos en la misma wifi | [En tu ordenador](#en-tu-ordenador) |
| En un servidor propio, siempre encendido | [Docker](#docker) |
| En un servidor propio con Linux, sin Docker | [Servicio de systemd](#servicio-de-systemd) |
| Jugadores por internet, abriendo los puertos 80 y 443 | Docker o systemd, y un [proxy inverso](#proxy-inverso-con-https) |
| Jugadores por internet, sin abrir puertos | Docker o systemd, y [Cloudflare Tunnel](#cloudflare-tunnel) |

En todos los casos:

- **Las partidas se guardan en memoria.** Si el servidor se reinicia, terminan.
- **Usa una sola instancia.** Dos instancias no comparten las salas.

## En tu ordenador

1. Descarga el archivo de tu sistema desde la [última versión](https://github.com/gdelgada/golang-bingo-web/releases/latest) y descomprímelo.
2. Ejecuta `bingo` (`bingo.exe` en Windows).
3. Abre <http://localhost:8000>, crea una sala y deja que los jugadores escaneen el QR.

Hay descargas para Linux y Windows. En macOS, instala [Go](https://go.dev/dl/) y ejecuta `go run github.com/gdelgada/golang-bingo-web@latest`.

El programa no está firmado, así que Windows puede avisar la primera vez: pulsa «Más información» y «Ejecutar de todas formas».

### Si los móviles no abren la página

- **Comprueba que están en la misma wifi.** Las redes de invitados suelen aislar los dispositivos.
- **Permite el programa en el cortafuegos.** Windows lo pregunta la primera vez: marca las redes privadas.
- **Revisa la dirección que aparece bajo el QR.** Con una VPN o varias redes puede no ser la correcta. Indícala tú:

  ```bash
  PUBLIC_URL=http://192.168.1.50:8000 ./bingo
  ```

  En Windows (PowerShell): `$env:PUBLIC_URL="http://192.168.1.50:8000"; .\bingo.exe`

### Probar una versión antes de publicarla

GitHub guarda durante 90 días los programas para Linux y Windows:

- **De cada pull request**, con cada commit: `bingo-1.0.0-pr.3.4f94603` es la versión de prueba del commit `4f94603` del PR 3. Se borra cuando llega código a `develop` y el PR ya está cerrado.
- **De `develop`**, cuando le llega código: `bingo-1.0.0`.

Inicia sesión en GitHub, abre la ejecución en [Build](https://github.com/gdelgada/golang-bingo-web/actions/workflows/build.yml) y descarga el archivo, al final de la página. Para saber qué versión estás usando: `bingo -version`.

## Docker

Copia el repositorio y crea un archivo `.env` junto a [`compose.yaml`](../compose.yaml):

```bash
# Dirección que abrirán los jugadores. Un contenedor no puede averiguarla.
PUBLIC_URL=http://192.168.1.50:8000
```

```bash
docker compose up -d                             # Construir y arrancar
docker compose logs -f                           # Ver el registro
git pull && docker compose up -d --build         # Actualizar
```

### Usar la imagen de Docker Hub

Así no hace falta construirla ni copiar el repositorio. En `compose.yaml`, cambia `build: .` por la imagen, con el usuario de Docker Hub que la publica:

```yaml
image: USUARIO/golang-bingo-web:latest
```

Se actualiza con `docker compose pull && docker compose up -d`. Para fijar una versión, cambia `latest` por su número.

### Publicar la imagen

GitHub la publica cuando llega código a `develop` o `main`, y con cada versión, si pasan los tests. Solo la guarda en Docker Hub: no despliega nada. Para activarlo:

1. En Docker Hub, crea un token de acceso con permiso de lectura y escritura.
2. En el repositorio de GitHub, abre **Settings → Secrets and variables → Actions**.
3. Añade la **variable** `DOCKERHUB_USERNAME` con tu usuario y el **secreto** `DOCKERHUB_TOKEN` con el token.

## Servicio de systemd

Para que arranque solo en un servidor con Linux, sin Docker. Con [Go](https://go.dev/dl/) instalado, compila el programa desde una copia del repositorio:

```bash
CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o compile/bingo .
sudo install -m 755 compile/bingo /usr/local/bin/bingo
```

Crea `/etc/systemd/system/bingo.service`:

```ini
[Unit]
Description=Bingo Master
After=network.target

[Service]
DynamicUser=yes
ExecStart=/usr/local/bin/bingo
Environment=SERVER_PORT=8000
Restart=always
RestartSec=5
NoNewPrivileges=true
ProtectHome=true
MemoryMax=512M

[Install]
WantedBy=multi-user.target
```

`DynamicUser` lo ejecuta con un usuario propio y sin privilegios. Si ya tenías el bingo abierto, ciérralo antes para liberar el puerto, y activa el servicio:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now bingo
curl -I http://localhost:8000                    # Debe responder 200 OK
sudo journalctl -u bingo -n 50 --no-pager        # Ver el registro
```

### Actualizar el servicio

Instala una vez el script [`update-service.sh`](../scripts/update-service.sh):

```bash
sudo install -m 755 scripts/update-service.sh /usr/local/sbin/update-bingo
```

Para cada versión nueva, compílala e instálala. **Las partidas en curso se pierden:**

```bash
CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o compile/bingo .
sudo update-bingo compile/bingo
```

El script reinicia el servicio y comprueba que responde. Si la versión nueva no funciona, recupera la anterior. Si es idéntica a la instalada, no reinicia nada.

> Usa la copia de `/usr/local/sbin`, no la del repositorio: así, quien pueda modificar el repositorio no puede cambiar lo que ejecutas con `sudo`.

### Actualizar al compilar

Opcional. Un administrador lo prepara una vez y, desde entonces, basta con compilar, sin `sudo`: systemd vigila `compile/bingo` y, cuando cambia, ejecuta `update-bingo`.

Instala el script `update-bingo` como en el [apartado anterior](#actualizar-el-servicio), aunque ya lo tuvieras: las copias antiguas no sirven. En los dos archivos siguientes, cambia `/ruta/al/repositorio` por la ruta completa de tu copia, y `USUARIO` por quien compila.

Crea `/etc/systemd/system/bingo-update.path`:

```ini
[Unit]
Description=Watch for new versions of Bingo Master

[Path]
PathChanged=/ruta/al/repositorio/compile/bingo

[Install]
WantedBy=multi-user.target
```

Crea `/etc/systemd/system/bingo-update.service`:

```ini
[Unit]
Description=Update Bingo Master

[Service]
Type=oneshot
Environment=READ_AS=USUARIO
ExecStart=/usr/local/sbin/update-bingo /ruta/al/repositorio/compile/bingo
TimeoutStartSec=5min
```

Activa la vigilancia. El servicio `bingo-update` no se activa: lo arranca ella.

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now bingo-update.path
```

Para publicar una versión, ejecuta [`build-service.sh`](../scripts/build-service.sh), que pasa los tests y compila. Unos segundos después puedes comprobar el resultado:

```bash
scripts/build-service.sh
systemctl status bingo-update.service            # Debe terminar con status=0/SUCCESS
cmp compile/bingo /usr/local/bin/bingo           # Sin respuesta: es la versión instalada
```

El detalle está en `sudo journalctl -u bingo-update -n 50 --no-pager`. Para volver a actualizar a mano: `sudo systemctl disable --now bingo-update.path`.

> - **Cada compilación que cambie el programa corta las partidas en curso**, también un `go build` a mano sobre `compile/bingo`.
> - **Quien pueda escribir en `compile/` decide qué se publica.** Da ese permiso solo a quien deba tenerlo. El programa se sigue ejecutando sin privilegios, no como root.

### Si va detrás de un proxy o un túnel

Añade a `[Service]`, con tu dirección:

```ini
Environment=PUBLIC_URL=https://bingo.example.com
Environment=TRUST_PROXY=true
IPAddressDeny=any
IPAddressAllow=localhost
```

Las dos últimas líneas cierran el acceso directo al puerto: solo se entra desde el propio servidor, donde está el proxy. En casa también habrá que usar la dirección pública. Aplica los cambios con `sudo systemctl daemon-reload && sudo systemctl restart bingo`.

## Proxy inverso con HTTPS

Para jugar por internet hace falta un dominio y un proxy que añada HTTPS. El proxy debe:

1. **Conservar la cabecera `Host`.** El servidor rechaza las conexiones que no vienen de su propia web, y para eso compara `Origin` con `Host`.
2. **Permitir WebSocket** en `/ws`.
3. **Añadir la IP de cada jugador** a `X-Forwarded-For`.

En el `.env` de la aplicación, o en el [servicio de systemd](#si-va-detrás-de-un-proxy-o-un-túnel):

```bash
PUBLIC_URL=https://bingo.example.com
TRUST_PROXY=true
```

Sin `TRUST_PROXY=true`, todos los jugadores comparten los límites de una sola IP: 100 conexiones y 10 salas.

> **Cierra el acceso directo al puerto de la aplicación.** Con `TRUST_PROXY=true`, quien llegue sin pasar por el proxy puede falsear su IP y saltarse los límites. En `compose.yaml`, publica el puerto solo para el propio servidor: `"127.0.0.1:8000:8000"`.

**Caddy** consigue el certificado y cumple los tres requisitos sin más ajustes:

```
bingo.example.com {
	reverse_proxy 127.0.0.1:8000
}
```

**nginx**, dentro del `server` que ya tiene el certificado:

```nginx
location / {
	proxy_pass http://127.0.0.1:8000;
	proxy_http_version 1.1;
	proxy_set_header Host $http_host;
	proxy_set_header Upgrade $http_upgrade;
	proxy_set_header Connection "upgrade";
	proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
	proxy_read_timeout 90s;
}
```

De `X-Forwarded-For` cuenta la **última** dirección, la que añade tu proxy, porque las anteriores las puede escribir cualquiera. Por eso debe haber un solo proxy delante de la aplicación.

## Cloudflare Tunnel

Publica el bingo con HTTPS sin abrir puertos en el router. Hace falta un dominio en Cloudflare, y hace el papel del proxy inverso: no pongas otro delante.

1. Configura `PUBLIC_URL`, `TRUST_PROXY=true` y el cierre del acceso directo, como en el [proxy inverso](#proxy-inverso-con-https).
2. Crea el túnel siguiendo la [guía de Cloudflare](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/get-started/create-remote-tunnel/). Publica tu subdominio con `http://localhost:8000` como **Service URL**.
3. No cambies **HTTP Host Header** en la ruta del túnel: la página abriría, pero no se podrían crear salas.

Para comprobarlo, crea una sala desde un móvil sin wifi, con datos, escanea el QR con otro dispositivo y saca una bola. Debe aparecer en los dos.

> **El bingo no tiene contraseña:** quien conozca la dirección puede crear salas, dentro de los límites de la aplicación.
