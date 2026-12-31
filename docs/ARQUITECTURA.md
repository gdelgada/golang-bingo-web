# Arquitectura

Bingo Master es un bombo de bingo para el navegador con salas compartidas. Una persona, el **anfitrión**, crea una sala y saca las bolas. Los **jugadores** entran con un código o un QR y siguen la partida desde su dispositivo.

Este documento explica cómo está hecho por dentro. Para usarlo, lee el [README](../README.md); para publicarlo, la [guía de despliegue](DESPLIEGUE.md).

- [Visión general](#visión-general)
- [Organización del código](#organización-del-código)
- [Arranque y cierre](#arranque-y-cierre)
- [Servidor HTTP](#servidor-http)
- [Salas](#salas)
- [Protocolo WebSocket](#protocolo-websocket)
- [Página web](#página-web)
- [Seguridad y límites](#seguridad-y-límites)
- [Tests](#tests)
- [Compilación y publicación](#compilación-y-publicación)
- [Limitaciones](#limitaciones)

## Visión general

Todo es un único programa en Go que lleva dentro la página web. No hay base de datos ni otros servicios.

```mermaid
flowchart LR
    host["Navegador del anfitrión"]
    player["Navegadores de los jugadores"]
    proxy["Proxy inverso o túnel<br/>(opcional)"]

    subgraph program["Programa bingo"]
        http["internal/server<br/>cabeceras y rutas"]
        static["Archivos web<br/>incluidos en el programa"]
        hub["internal/rooms<br/>Hub: salas y conexiones"]
        game["internal/game<br/>un bombo por sala"]
    end

    host --> proxy
    player --> proxy
    proxy --> http
    http -->|"GET /"| static
    http -->|"GET /ws (WebSocket)"| hub
    hub --> game
```

Las decisiones que explican casi todo lo demás:

| Decisión | Consecuencia |
| --- | --- |
| **El servidor es el dueño de la partida.** El navegador solo pide acciones y muestra el estado que recibe. | Nadie puede alterar el sorteo desde su página, y una recarga no pierde la partida. |
| **Cada cambio envía el estado completo**, no solo la diferencia. | Quien se reconecta se pone al día con un solo mensaje. |
| **Todo se guarda en memoria.** | No hay nada que instalar, pero un reinicio termina las partidas y solo puede haber una instancia. |
| **La página es HTML, CSS y JavaScript sin compilar**, y no carga nada de otros sitios. | Funciona sin internet y basta con Go para construirla. |

## Organización del código

| Ruta | Responsabilidad |
| --- | --- |
| [`main.go`](../main.go) | Une las piezas: opciones, arranque, cierre y comprobación de salud |
| [`internal/config`](../internal/config) | Lee y valida la configuración |
| [`internal/game`](../internal/game) | El bombo: qué bolas hay, cuáles han salido y cómo se saca la siguiente |
| [`internal/rooms`](../internal/rooms) | Salas, conexiones, protocolo y límites |
| [`internal/server`](../internal/server) | Rutas HTTP, cabeceras de seguridad, archivos y direcciones |
| [`web`](../web) | La página web y el código que la incluye en el programa |
| [`scripts`](../scripts) | Compilación, publicación y actualización del servicio |

Dependencias entre paquetes:

```mermaid
flowchart TD
    main --> config["internal/config"]
    main --> server["internal/server"]
    main --> rooms["internal/rooms"]
    main --> web
    server --> config
    server --> rooms
    rooms --> game["internal/game"]
```

`game` no sabe nada de redes ni de salas, y `rooms` no conoce la configuración: `server` le pasa funciones para averiguar la IP y la dirección pública de cada petición.

Solo hay dos dependencias externas: [`coder/websocket`](https://github.com/coder/websocket) y [`godotenv`](https://github.com/joho/godotenv). La página incluye una copia de una biblioteca para generar códigos QR.

## Arranque y cierre

Al arrancar, `main.go`:

1. Carga `.env`, si existe. Las variables que ya están en el entorno tienen prioridad.
2. Valida la configuración. Un valor incorrecto impide arrancar.
3. Elige los archivos web: los incluidos en el programa o los de `PUBLIC_DIR`.
4. Crea el `Hub` y el servidor HTTP, y empieza a escuchar.

Con `SIGINT` o `SIGTERM` deja de aceptar peticiones, cierra las conexiones WebSocket con el código 1001 y espera hasta 8 segundos, menos de los 10 que da Docker.

Opciones de la línea de órdenes:

- `-version` muestra la versión: el archivo [`VERSION`](../VERSION), más un sufijo en las compilaciones de prueba.
- `-healthcheck` pide la página al servidor local y termina con error si no responde. La usan Docker y el script de actualización, porque la imagen no tiene shell.

## Servidor HTTP

Hay dos rutas, y las dos pasan por las cabeceras de seguridad:

- **`GET /`** sirve los archivos web ([`static.go`](../internal/server/static.go)). Nunca lista directorios. El navegador guarda los archivos, pero pregunta si han cambiado; como los incluidos en el programa no tienen fecha, se calcula un `ETag` al arrancar.
- **`GET /ws`** abre la conexión WebSocket de las salas.

[`address.go`](../internal/server/address.go) resuelve dos preguntas sobre direcciones:

- **Qué IP tiene el cliente**, para los límites. Con `TRUST_PROXY=true` es la última de `X-Forwarded-For`, la única que añade el proxy. Las IPv6 se agrupan por red `/64`.
- **Qué dirección abrirán los jugadores**, para el QR. Es `PUBLIC_URL`, si está definida. Si el anfitrión entró por `localhost`, es la IP del ordenador en su red. En otro caso, sirve la misma que usa el anfitrión.

## Salas

### Datos

```mermaid
classDiagram
    class Hub {
        rooms: por código
        clients: conexiones
        contadores por IP
        mu: un solo mutex
    }
    class room {
        id: código de 6 caracteres
        token: secreto del anfitrión
        autoDraw: tiempo entre bolas
        expiry, nextDraw, guestsTimer
    }
    class client {
        ip
        queue: 16 mensajes
    }
    class guest {
        id: secreto del navegador
        name
        online: número de conexiones
    }
    class Game {
        drum: bolas que han salido
        remaining
        lastBall
        finished
        theme
    }
    Hub "1" --> "*" room
    Hub "1" --> "*" client
    room "1" --> "1" Game
    room "1" --> "0..1" client : anfitrión
    room "1" --> "*" client : jugadores
    room "1" --> "*" guest : quienes han entrado
```

`client` es una **conexión** y `guest` es una **persona**. Por eso un jugador que se reconecta sigue siendo el mismo en la lista del anfitrión, y se puede mostrar quién está desconectado.

### Concurrencia

- **Un solo mutex, `Hub.mu`**, protege las salas, las conexiones y las partidas. `game.Game` no necesita protección propia.
- **Cada conexión usa tres goroutines**: leer, escribir y enviar un ping cada 30 segundos.
- **Enviar nunca bloquea.** Los mensajes van a la cola de cada cliente. Si se llena, se desconecta a ese cliente, para que no retrase a los demás.
- **Los temporizadores vuelven a comprobar el estado** al obtener el mutex, porque pueden haberse cancelado mientras lo esperaban.

### Vida de una partida

```mermaid
stateDiagram-v2
    state "En juego" as playing
    state "Sin bolas" as empty
    state "Terminada" as finished

    [*] --> playing : CREATE_ROOM
    playing --> playing : sale una bola
    playing --> empty : sale la última bola
    empty --> finished : FINISH_GAME
    playing --> playing : NEW_GAME
    empty --> playing : NEW_GAME
    finished --> playing : NEW_GAME
```

El estado «Sin bolas» da tiempo a comprobar los cartones antes de que el anfitrión termine la partida. En los datos es `isGameActive: false` con `isFinished: false`.

La sala es independiente de la partida: `NEW_GAME` devuelve las bolas al bombo sin que nadie tenga que volver a entrar. También detiene el sorteo automático.

La sala se cierra cuando el anfitrión envía `CLOSE_ROOM` o pasa 10 minutos desconectado.

### Sorteo

`Draw` elige entre las bolas que quedan con `crypto/rand`, de modo que todas tienen la misma probabilidad y no se pueden predecir a partir de las anteriores.

En el **sorteo automático**, de 3 a 120 segundos, el servidor lleva el tiempo y el navegador solo muestra la cuenta atrás. Se detiene mientras el anfitrión está desconectado, porque nadie podría pausarlo. La espera empieza de nuevo cuando vuelve.

### Reconexión

```mermaid
sequenceDiagram
    participant A as Anfitrión
    participant S as Servidor
    participant J as Jugador

    A->>S: CREATE_ROOM (bolas, tema)
    S-->>A: ROOM_CREATED (código, token, estado)
    Note over A: Guarda el token en localStorage
    J->>S: JOIN_ROOM (código, nombre, playerId)
    S-->>J: JOINED_ROOM (estado)
    S-->>A: PLAYERS
    A->>S: DRAW_BALL
    S-->>A: GAME_UPDATE (estado)
    S-->>J: GAME_UPDATE (estado)

    Note over A,S: El anfitrión pierde la conexión
    S-->>J: HOST_AWAY
    Note over S: La sala espera 10 minutos
    A->>S: RESUME_ROOM (código, token)
    S-->>J: HOST_BACK
    S-->>A: ROOM_RESUMED (estado)
    S-->>A: PLAYERS
```

Si el anfitrión abre la sala en otra página, la nueva sustituye a la anterior, que recibe el código de cierre 4000 y no intenta reconectarse.

## Protocolo WebSocket

Son mensajes de texto JSON con un campo `type`. Están definidos en [`messages.go`](../internal/rooms/messages.go). Una conexión solo puede estar en una sala.

### Del navegador al servidor

| Mensaje | Campos | Quién | Efecto |
| --- | --- | --- | --- |
| `CREATE_ROOM` | `drumSize`, `theme` | Cualquiera | Crea una sala y convierte al remitente en anfitrión |
| `JOIN_ROOM` | `roomId`, `playerId`, `name` | Cualquiera | Entra como jugador |
| `RESUME_ROOM` | `roomId`, `hostToken` | Cualquiera con el token | Recupera la sala como anfitrión |
| `DRAW_BALL` | | Anfitrión | Saca una bola |
| `SET_AUTO_DRAW` | `seconds` (0 lo detiene) | Anfitrión | Cambia el sorteo automático |
| `FINISH_GAME` | | Anfitrión | Termina la partida, si no quedan bolas |
| `NEW_GAME` | | Anfitrión | Empieza otra partida en la misma sala |
| `CLOSE_ROOM` | | Anfitrión | Cierra la sala |
| `PING` | | Cualquiera | Comprueba que el servidor responde |

### Del servidor al navegador

| Mensaje | Campos | Destino |
| --- | --- | --- |
| `ROOM_CREATED` | `roomId`, `hostToken`, `publicUrl`, `state` | Anfitrión |
| `ROOM_RESUMED` | `roomId`, `publicUrl`, `seconds`, `state` | Anfitrión |
| `JOINED_ROOM` | `roomId`, `hostAway`, `state` | Jugador |
| `GAME_UPDATE` | `state` | Toda la sala |
| `AUTO_DRAW` | `seconds` | Anfitrión |
| `PLAYERS` | `players`: lista de `name` y `online` | Anfitrión |
| `HOST_AWAY`, `HOST_BACK` | | Jugadores |
| `ROOM_CLOSED` | | Toda la sala |
| `ERROR` | `code` | Quien envió el mensaje |
| `PONG` | | Quien envió `PING` |

Los campos vacíos, `false` o `0` se omiten, salvo dentro de `state`. Por ejemplo, un `AUTO_DRAW` sin `seconds` significa que está detenido.

El estado de la partida, `state`, tiene esta forma:

```json
{
  "drum": [false, true, false],
  "lastBall": 2,
  "drumSize": 3,
  "isGameActive": true,
  "isFinished": false,
  "theme": "default"
}
```

La bola `n` está en la posición `n-1` de `drum`. `lastBall` es `null` hasta que sale la primera. El ejemplo está abreviado: el mínimo real es de 10 bolas.

### Errores

El servidor envía un código y la página lo traduce: `INVALID_MESSAGE`, `INVALID_GAME`, `ALREADY_IN_ROOM`, `SERVER_FULL`, `TOO_MANY_ROOMS`, `TOO_MANY_ATTEMPTS`, `ROOM_NOT_FOUND`, `ROOM_FULL`, `NOT_HOST` y `GAME_FINISHED`.

Un token incorrecto da el mismo `ROOM_NOT_FOUND` que una sala inexistente, para no revelar qué salas existen.

## Página web

Es una sola página con cuatro pantallas: bienvenida, unirse, configurar y partida. Los scripts se cargan en este orden y comparten su contenido mediante `globalThis`:

| Script | Contenido |
| --- | --- |
| `i18n.js` | Textos en español e inglés |
| `options.js` | Opciones de cada dispositivo: voz, número grande y vibración |
| `vendor/qrcode.js` | Biblioteca de códigos QR |
| `room-link.js` | Enlaces a las salas y dibujo del QR |
| `connection.js` | Conexión WebSocket con reconexión automática |
| `app.js` | Estado, pantallas, eventos y mensajes del servidor |

**Datos.** `gameState`, en `app.js`, es una copia de los últimos valores recibidos. El recorrido es siempre el mismo: un clic envía un mensaje, el servidor responde con el estado y `updateGame` vuelve a dibujar.

**Conexión.** `Connection` envía `PING` cada 25 segundos y da la conexión por perdida si no hay respuesta en 10. Los reintentos se espacian desde 1 hasta 15 segundos, con una parte aleatoria para que no vuelvan todos a la vez. También comprueba la conexión cuando el móvil se despierta o recupera la red.

**Primer mensaje.** Cada conexión empieza enviando `greeting`, que crea, une o recupera una sala. Tras crear una, pasa a ser `RESUME_ROOM`, para que una reconexión no cree otra.

**Enlaces.** El código va detrás de `#`, como en `/#room=ABC234`, así que no se envía al pedir la página ni aparece en los registros. Abrir el enlace no entra directamente en la sala: los móviles solo permiten la voz y la vibración después de un toque.

**Datos guardados** en `localStorage`:

| Clave | Contenido |
| --- | --- |
| `bingoHostRoom` | Código y token de la sala del anfitrión |
| `bingoPlayerId` | Identificador secreto del jugador |
| `bingoPlayerName` | Último nombre usado |
| `bingoAutoSeconds` | Último intervalo del sorteo automático |
| `bingoOptions` | Voz, número grande y vibración |
| `bingoLanguage` | Idioma elegido |

## Seguridad y límites

No hay cuentas ni contraseñas. El acceso depende de estos valores aleatorios:

| Valor | Lo genera | Permite |
| --- | --- | --- |
| Código de sala | Servidor | Entrar como jugador |
| Token del anfitrión | Servidor | Controlar la sala. Nunca se envía a los jugadores |
| `playerId` | Navegador | Que el anfitrión reconozca a quien vuelve. Nunca se envía a nadie más |

Otras protecciones:

- **Otras webs no pueden conectarse:** la conexión WebSocket exige que `Origin` coincida con `Host`.
- **La política de contenido (CSP)** solo permite recursos propios y prohíbe mostrar la página dentro de otra.
- **Los nombres se limpian** en el servidor, sin caracteres invisibles y con 20 como máximo, y la página los inserta como texto, no como HTML.
- **`PUBLIC_DIR` no permite salir** del directorio mediante enlaces simbólicos.
- **La imagen de Docker** no tiene shell y usa un usuario sin privilegios. `compose.yaml` añade un sistema de archivos de solo lectura.

Los límites, en [`limits.go`](../internal/rooms/limits.go), evitan abusos y acotan la memoria:

| Límite | Valor |
| --- | --- |
| Conexiones en total / por IP | 2000 / 100 |
| Salas en total / por IP | 500 / 10 |
| Jugadores por sala | 200 |
| Tamaño de un mensaje | 4096 bytes |
| Mensajes por segundo y conexión | 20 |
| Códigos erróneos por conexión | 5 |
| Códigos erróneos por IP y minuto | 30 |
| Espera al anfitrión | 10 minutos |

## Tests

| Qué | Orden |
| --- | --- |
| Servidor | `go test -race ./...` |
| Página web (Node.js 22 o posterior) | `node --test web/tests/*.test.mjs` |

Algunos valores están repetidos en Go y en la página. Si cambias uno, cambia el otro:

| Valor | Go | Página |
| --- | --- | --- |
| Longitud del código | `codeLength`, en `codes.go` | `ROOM_CODE_LENGTH`, en `app.js`, y `ROOM_HASH`, en `room-link.js` |
| Cierre por otra página | `statusReplaced`, en `client.go` | `REPLACED_BY_ANOTHER_PAGE`, en `app.js` |
| Longitud del nombre | `maxNameLength`, en `guests.go` | `playerName`, en `index.html` |
| Intervalo automático | `minAutoSeconds` y `maxAutoSeconds`, en `limits.go` | `autoSeconds`, en `index.html` |
| Número de bolas | `MinBalls` y `MaxBalls`, en `game.go` | `drumSize`, en `index.html` |

Los tests de la página comprueban que coincidan la longitud del nombre y el intervalo automático, y que los errores que ven los jugadores tengan texto.

## Compilación y publicación

El programa se compila sin CGO, así que el resultado es un único archivo. GitHub Actions tiene cuatro flujos:

| Flujo | Cuándo | Qué hace |
| --- | --- | --- |
| `test.yml` | Lo llama `build.yml` | Formato, dependencias, `go vet`, tests, vulnerabilidades e imagen de Docker |
| `build.yml` | Pull requests, `develop` y `main` | Tras los tests, guarda los programas o publica la imagen |
| `release.yml` | Etiquetas `v*.*.*` | Comprueba la versión, publica la imagen y crea la versión en GitHub |
| `clean.yml` | Llega código a `develop` | Borra los programas de prueba de pull requests cerrados |

Ninguno despliega la aplicación. En un servidor con systemd, [`build-service.sh`](../scripts/build-service.sh) compila y [`update-service.sh`](../scripts/update-service.sh) instala la versión nueva, y recupera la anterior si falla. El [README](../README.md#versions-and-downloads) detalla las ramas y versiones.

## Limitaciones

- **Reiniciar o actualizar termina las partidas.** Evitarlo exigiría guardar las salas fuera del proceso.
- **Solo puede haber una instancia.** Con varias, dos personas con el mismo código podrían llegar a servidores distintos.
- **Un único mutex** serializa todas las salas. Es sencillo y basta para los límites actuales; si crecieran mucho, lo natural sería un mutex por sala.
- **El servidor no conoce los cartones.** No comprueba líneas ni bingos: eso lo hacen las personas.
