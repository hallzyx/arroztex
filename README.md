# ArrozTex 0.1.0

Aplicación de escritorio en español para revisar la privacidad de archivos antes de compartirlos. Proyecto independiente en Go y Wails con HTML, CSS y JavaScript integrados. No necesita Docker, un servidor de base de datos ni una GPU dedicada.

## Primera sesión

1. Abre ArrozTex desde el menú de aplicaciones. **Laboratorio Atlas** contiene doce documentos ficticios con siete señales de ejemplo.
2. Selecciona **Privacidad** en el mapa. Comprueba la explicación y marca una señal como revisada. El estado es una anotación personal. La app no modifica el archivo.
3. Abre un ZIP, un HAR o un texto con **Abrir archivo**. No introduzcas material ajeno ni credenciales reales para practicar.
4. Usa **Exportar informe** antes de salir y elige un nombre nuevo. El informe Markdown sustituye los nombres por códigos y omite valores y respuestas de IA. Aun así, comprueba los metadatos antes de compartirlo.

## Instalación

- **Windows 10 y Windows 11 x64**. El instalador sin firma instala para el usuario actual en la carpeta local de programas y crea un acceso en Inicio. Necesita Microsoft Edge WebView2 Runtime. Si falta, usa la distribución Evergreen de Microsoft en https://developer.microsoft.com/microsoft-edge/webview2/. Windows puede advertir que el editor no está identificado. Verifica la procedencia y el hash. No desactives protecciones. Para desinstalar, usa Aplicaciones de Windows.
- **Linux x86-64**. Paquete DEB para sistemas con GTK 3 y WebKitGTK 4.1, construido en Debian 13. Se instala con el gestor de paquetes. Requiere sesión gráfica. Para quitarlo, desinstala el paquete arroztex. Los informes que guardes permanecerán en tu disco.

Las compilaciones son preliminares. Se probaron las funciones de Go y los controles con un entorno DOM simulado. No se ha validado el inicio en un escritorio real de Windows o Linux, el instalador en un equipo real ni el servicio de IA con una cuenta de pago.

## IA opcional

En **Proveedor de IA** selecciona Vercel Token Pass. El modelo propuesto es deepseek/deepseek-v4.1-flash y la base es https://ai-gateway.vercel.sh/v1. Introduce tu propia clave de AI Gateway en la ventana, nunca en el repositorio. Una clave limitada a Token Pass evita que el consumo pase al saldo normal cuando se agote la cuota. Consulta https://vercel.com/docs/ai-gateway/token-pass.

Pulsa **Aplicar**, elige una consulta y comprueba el texto y el destino. Solo **Confirmar y enviar** realiza la petición. Se envía una instrucción predefinida con recuentos, títulos de reglas, modelo y, si procede, la clave como autenticación. No se transmite el nombre ni el contenido de los archivos. La respuesta se muestra como texto. La IA no ejecuta acciones. Puedes borrar la clave con **Olvidar clave** o cerrar la aplicación.

También se admite OpenAI o un proveedor con Chat Completions sin streaming. Indica la URL base con su prefijo de versión, por ejemplo http://127.0.0.1:11434/v1 para un servicio local ya instalado. Escribe el identificador exacto que admite ese servicio. La aplicación añade /chat/completions. Solo admite HTTP en el equipo local. Una API remota necesita HTTPS. Los modelos locales se administran por separado.

## Qué se comprueba

Nueve reglas buscan indicios de exposición de secretos, cabeceras de sesión, permisos amplios, instrucciones no confiables, caracteres invisibles y operaciones de instalación. Se inspeccionan también cabeceras y cookies estructuradas de HAR. Los resultados son indicios con posibles falsos positivos y negativos. Los archivos comprimidos se leen en memoria y no se ejecutan. No es un antivirus. No inicia escaneos de red, no intercepta tráfico ni automatiza ataques.

Se admite UTF-8. Máximo de 64 MiB por ZIP, 8.000 entradas, 32 MiB de lectura descomprimida, 3 MiB por archivo y 500 señales agrupadas. Una regla de texto muestra la primera línea de coincidencia por archivo. Revisa las omisiones. Los nombres de archivo se ven en la ventana. Si compartes capturas de pantalla, ocúltalos. Las 12 revisiones más recientes se conservan en memoria durante la sesión. El sistema y el motor web pueden conservar sus propios datos de uso. No se incluyen analítica de producto, actualización automática ni extensiones.

## Desarrollo

Requisitos de referencia: Go 1.27.5, Wails v2 fijado en go.mod, Git y conexión para descargar módulos. La interfaz no necesita Node. Para Linux instala las cabeceras de GTK 3 y WebKitGTK 4.1 y un compilador de C. Para generar el instalador de Windows se necesita NSIS 3.11 con Unicode. El código fuente incluye iconos e instrucciones de empaquetado. El recurso binario de Windows se vuelve a generar al compilar.

Desde la raíz del proyecto, en Bash de Linux x64, con las herramientas anteriores en PATH:

```sh
mkdir -p dist
go mod download
go mod verify
go test -tags webkit2_41 ./...
go vet -tags webkit2_41 ./...
go build -buildvcs=false -trimpath -tags production,webkit2_41 -ldflags="-s -w" -o dist/arroztex .
sh packaging/linux.sh
go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -manifest packaging/ArrozTex.manifest -ico packaging/ArrozTex.ico -o app_windows_amd64.syso
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -tags production -ldflags="-s -w -H windowsgui" -o dist/ArrozTex.exe .
makensis -INPUTCHARSET UTF8 packaging/installer.nsi
```

En Windows PowerShell, con Go y NSIS en PATH:

```powershell
New-Item -ItemType Directory -Force dist
go mod download
go mod verify
go test ./...
go run github.com/akavel/rsrc@v0.10.2 -arch amd64 -manifest packaging/ArrozTex.manifest -ico packaging/ArrozTex.ico -o app_windows_amd64.syso
go build -buildvcs=false -trimpath -tags production -ldflags="-s -w -H windowsgui" -o dist/ArrozTex.exe .
makensis -INPUTCHARSET UTF8 packaging/installer.nsi
```

## Estructura y evolución

- review.go contiene las reglas y la lectura de archivos. review_test.go incluye pruebas de privacidad, red y límites.
- assistant.go limita el contexto que llega al modelo. app.go gestiona sesiones y exportaciones. ui contiene la interfaz.
- La rama principal usa Go. Como experimento futuro, se puede comparar el análisis de textos sintéticos en Blood con las mismas pruebas de referencia. Esta versión no incluye un compilador ni una implementación en Blood.
- El código propio se distribuye con licencia MIT. AVISOS.txt reúne licencias de componentes de terceros. No incluyas capturas HAR, claves ni informes de terceros en contribuciones.
