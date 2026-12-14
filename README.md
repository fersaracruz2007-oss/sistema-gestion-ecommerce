# Sistema de Gestión de E-commerce

## 1. Descripción del proyecto

El Sistema de Gestión de E-commerce es una aplicación desarrollada en el lenguaje de programación Go, que permite administrar las operaciones básicas de una tienda en línea.

El proyecto cuenta con una aplicación de consola y una API REST que permite acceder a las principales funcionalidades mediante solicitudes HTTP e intercambio de información en formato JSON.

El sistema está organizado en diferentes módulos para facilitar la administración de productos, clientes, inventario y pedidos.

## 2. Objetivo

Desarrollar un sistema de gestión de comercio electrónico aplicando conceptos de programación orientada a objetos, organización por paquetes, reutilización de código, manejo de errores y generación de servicios web.

## 3. Funcionalidades principales

### Gestión de productos
- Registrar productos.
- Mostrar productos con sus identificadores.
- Buscar productos.
- Actualizar información.
- Eliminar productos.

### Gestión de clientes
- Registrar clientes.
- Mostrar clientes con sus identificadores.
- Buscar clientes.
- Actualizar información.

### Gestión de inventario
- Consultar el inventario.
- Consultar existencias de productos.
- Aumentar el stock.
- Reducir el stock.
- Validar que exista suficiente cantidad disponible.

### Gestión de pedidos y ventas
- Registrar pedidos.
- Seleccionar clientes y productos mediante sus identificadores.
- Calcular el total de cada pedido.
- Descontar automáticamente las unidades vendidas del inventario.
- Mostrar los pedidos registrados.

### API REST
- Verificar el estado del servidor.
- Registrar, consultar, actualizar y eliminar productos.
- Registrar y consultar clientes.
- Consultar y modificar el inventario.
- Registrar y consultar pedidos.
- Procesar información mediante JSON.
- Validar datos y devolver respuestas de error cuando corresponde.

## 4. Organización del proyecto

El proyecto está dividido en paquetes independientes para mantener el código organizado y facilitar su mantenimiento.

```text
ecommerce/
│
├── main.go
├── go.mod
├── README.md
│
├── app/
│   └── app.go
│
├── api/
│   ├── server.go
│   ├── producto_handler.go
│   ├── cliente_handler.go
│   ├── inventario_handler.go
│   └── pedido_handler.go
│
├── cmd/
│   └── api/
│       └── main.go
│
├── productos/
│   ├── producto.go
│   └── producto_test.go
│
├── clientes/
│   ├── cliente.go
│   └── cliente_test.go
│
├── inventario/
│   ├── inventario.go
│   └── inventario_test.go
│
└── pedidos/
    ├── pedido.go
    └── pedido_test.go
```

## 5. Conceptos de programación orientada a objetos aplicados

- **Estructuras:** representan las entidades principales del sistema, como productos, clientes y pedidos.
- **Métodos:** permiten realizar operaciones sobre las estructuras.
- **Constructores:** permiten crear objetos validando sus datos.
- **Encapsulamiento:** los atributos de las estructuras se mantienen privados y se accede a ellos mediante métodos.
- **Interfaces:** se utiliza la interfaz `Informacion` para establecer un comportamiento común.
- **Polimorfismo:** productos y clientes implementan el método `MostrarInformacion()`, permitiendo mostrar sus datos mediante una misma interfaz.
- **Manejo de errores:** se validan los datos ingresados y se controlan situaciones como precios inválidos, cantidades incorrectas y stock insuficiente.

## 6. Tecnologías utilizadas

- Lenguaje de programación: Go.
- Entorno de desarrollo: Visual Studio Code.
- Protocolo de comunicación: HTTP.
- Formato de intercambio de datos: JSON.
- Control de versiones: Git.
- Repositorio: GitHub.
- Herramienta de pruebas: PowerShell.

## 7. Servicios web implementados

La API utiliza el puerto 8080 y cuenta con los siguientes endpoints:

| Método | Endpoint | Funcionalidad |
|---|---|---|
| GET | `/api/salud` | Verificar el estado del servidor. |
| GET | `/api/productos` | Consultar productos. |
| POST | `/api/productos` | Registrar productos. |
| PUT | `/api/productos/{id}` | Actualizar productos. |
| DELETE | `/api/productos/{id}` | Eliminar productos. |
| GET | `/api/clientes` | Consultar clientes. |
| POST | `/api/clientes` | Registrar clientes. |
| GET | `/api/inventario` | Consultar inventario general. |
| GET | `/api/inventario/{id}` | Consultar existencias por producto. |
| PUT | `/api/inventario/{id}/aumentar` | Aumentar existencias. |
| PUT | `/api/inventario/{id}/reducir` | Reducir existencias. |
| GET | `/api/pedidos` | Consultar pedidos. |
| POST | `/api/pedidos` | Registrar pedidos. |

En total, se implementaron 13 operaciones HTTP para administrar las principales funcionalidades del sistema.

## 8. Serialización de datos mediante JSON

Se utilizó el paquete `encoding/json` de Go para convertir estructuras del programa en datos JSON y procesar la información recibida desde las solicitudes HTTP.

Ejemplo de información para registrar un producto:

```json
{
  "nombre": "Camiseta",
  "precio": 15,
  "stock": 10
}
```

Ejemplo de respuesta JSON:

```json
{
  "id": 1,
  "nombre": "Camiseta",
  "precio": 15,
  "stock": 10
}
```

La serialización permite enviar los datos del sistema en un formato organizado, mientras que la deserialización permite recibir información JSON y convertirla en estructuras de Go.

## 9. Ejecución del proyecto

### Ejecutar la aplicación de consola

Desde la carpeta principal del proyecto:

```bash
go run .
```

### Ejecutar la API

Desde la carpeta principal del proyecto:

```bash
go run ./cmd/api
```

El servidor se ejecuta en el puerto 8080.

### Ejecutar las pruebas

```bash
go test ./...
```

### Aplicar formato al código

```bash
go fmt ./...
```

## 10. Pruebas del sistema

Se implementaron pruebas unitarias en los paquetes de productos, clientes, inventario y pedidos para comprobar el funcionamiento de sus operaciones y validaciones.

También se realizaron pruebas de los servicios web mediante solicitudes HTTP desde PowerShell, verificando el registro, consulta, actualización y eliminación de información.

Se comprobó el funcionamiento de las operaciones de inventario y pedidos, incluyendo la validación de stock insuficiente.

## 11. Consideraciones

Los registros de la aplicación se almacenan en memoria durante la ejecución. Por esta razón, los datos se reinician al cerrar el programa o detener el servidor. El proyecto no utiliza actualmente una base de datos persistente.

## 12. Conclusión

El desarrollo de este proyecto permitió aplicar conocimientos del lenguaje Go y fortalecer el uso de la programación orientada a objetos. La separación del sistema en paquetes facilita su organización, comprensión y mantenimiento. Además, la implementación de servicios web permite acceder a las funcionalidades mediante solicitudes HTTP e intercambio de información JSON.

Las pruebas realizadas permitieron comprobar el funcionamiento de las operaciones y la gestión de errores. Este proyecto representa una base para futuras mejoras, como la integración de una base de datos, autenticación de usuarios y mecanismos adicionales de seguridad.