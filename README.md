# Interseguro Matrix QR API (Golang)

Esta API en Go (Golang) está desarrollada con el framework **Fiber**. Tiene la responsabilidad de recibir una matriz rectangular de números y devolver su **Factorización QR** mediante el algoritmo de ortogonalización de Gram-Schmidt. Esta API es la primera parte de la solución del desafío técnico y su resultado (las matrices Q y R) está diseñado para ser consumido por la API en Node.js para un posterior cálculo de estadísticas y operaciones adicionales.

## Requisitos Previos

- **Go** >= 1.21 (para ejecución local)
- **Docker** y **Docker Compose** (opcional, para despliegue en contenedores)

---

## 🚀 Levantamiento Local

Si deseas ejecutar la aplicación directamente en tu máquina local sin usar Docker, sigue estos pasos:

1. **Clonar o acceder al directorio del proyecto**:
   Asegúrate de estar en el directorio `app-interseguro-golang`.

2. **Descargar las dependencias**:
   El proyecto utiliza módulos de Go. Para descargar las dependencias necesarias, ejecuta:
   ```bash
   go mod download
   ```

3. **Ejecutar la aplicación**:
   Puedes ejecutar la aplicación en modo de desarrollo con el siguiente comando:
   ```bash
   go run main.go
   ```
   *La API se levantará y escuchará en el puerto `3000` (http://localhost:3000).*

4. **(Opcional) Compilar el ejecutable**:
   Si deseas generar el binario compilado:
   ```bash
   go build -o server .
   ./server
   ```

---

## 🐳 Levantamiento con Docker y Docker Compose

El proyecto cuenta con un `Dockerfile` optimizado (usando multi-stage build para reducir el peso de la imagen final) y un archivo `docker-compose.yml` para facilitar el despliegue.

### Usando Docker Compose (Recomendado)

La forma más rápida y sencilla de levantar la API es usando Docker Compose:

1. **Levantar el contenedor en segundo plano**:
   ```bash
   docker-compose up -d --build
   ```
   *La API estará disponible en el puerto `3000` (http://localhost:3000).*

2. **Detener el contenedor**:
   ```bash
   docker-compose down
   ```

### Usando Docker (Comandos manuales)

Si prefieres usar los comandos clásicos de Docker:

1. **Construir la imagen de Docker**:
   ```bash
   docker build -t go-matrix-api .
   ```

2. **Ejecutar el contenedor**:
   ```bash
   docker run -d -p 3000:3000 --name go-matrix-api-container go-matrix-api
   ```
   *La API estará disponible de igual manera en el puerto `3000` (http://localhost:3000).*

---

## 📖 Documentación de la API

La API cuenta con un único endpoint principal encargado de procesar la matriz de entrada.

### Factorización QR

- **Endpoint**: `/matrix/qr`
- **Método**: `POST`
- **Content-Type**: `application/json`

#### Body de la Petición (Request)

Recibe un objeto JSON con la propiedad `matrix`, que debe ser un array de arrays de números (float).

**Ejemplo de Petición:**
```json
{
  "matrix": [
    [12, -51, 4],
    [6, 167, -68],
    [-4, 24, -41]
  ]
}
```

#### Respuesta Esperada (Response)

Devuelve un JSON con el cálculo de la Factorización QR, obteniendo las matrices **Q** (matriz ortogonal) y **R** (matriz triangular superior).

**Ejemplo de Respuesta (200 OK):**
```json
{
  "Q": [
    [-0.8571428571428571, 0.3942857142857143, 0.3314285714285714],
    [-0.42857142857142855, -0.9028571428571428, -0.03428571428571429],
    [0.2857142857142857, -0.17142857142857143, 0.9428571428571428]
  ],
  "R": [
    [-14, -21, 14],
    [0, -175, 70],
    [0, 0, -35]
  ]
}
```

#### Casos de Error

- **400 Bad Request**: Si el cuerpo del JSON está mal formado o tiene tipos de datos incorrectos.
  ```json
  {
    "error": "body inválido"
  }
  ```
- **400 Bad Request**: Si se envía una matriz vacía.
  ```json
  {
    "error": "la matriz no puede estar vacía"
  }
  ```

---

## 🛠 Estructura del Código

- `main.go`: Punto de entrada de la aplicación, configura Fiber y expone el servidor en el puerto 3000.
- `handlers/matrix.go`: Capa de controladores donde se reciben y validan los requests HTTP (endpoint `/matrix/qr`).
- `services/qr.go`: Capa de servicios que implementa la lógica matemática dura de la factorización QR mediante el proceso de Gram-Schmidt.

## 💡 Mejores Prácticas Implementadas

- **Separación de Responsabilidades**: El enrutamiento y parseo de peticiones (handlers) está aislado de la lógica de negocio pura y cálculos matemáticos (services).
- **Manejo de Errores**: Se validan los requests previniendo caídas del sistema ante inputs inesperados.
- **Eficiencia en Despliegue**: Se utiliza una imagen Docker "multi-stage build", permitiendo construir el proyecto en una imagen robusta de Go y ejecutándolo en una imagen ligera de Alpine para ahorrar memoria.
