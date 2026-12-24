# Guía de despliegue

Elige según quién va a jugar:

| Situación | Opción |
| --- | --- |
| Todos en la misma wifi | [En tu ordenador](#en-tu-ordenador) |
| En un servidor propio, siempre encendido | [Docker](#docker) |
| Jugadores por internet | [Docker](#docker) y un [proxy inverso](#proxy-inverso-con-https) |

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

## Proxy inverso con HTTPS

Para jugar por internet hace falta un dominio y un proxy que añada HTTPS. El proxy debe:

1. **Conservar la cabecera `Host`.** El servidor rechaza las conexiones que no vienen de su propia web, y para eso compara `Origin` con `Host`.
2. **Permitir WebSocket** en `/ws`.
3. **Añadir la IP de cada jugador** a `X-Forwarded-For`.

En el `.env` de la aplicación:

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
