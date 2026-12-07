# Sistema de Gestión de E-commerce

## 1. Descripción del proyecto

El Sistema de Gestión de E-commerce es una aplicación desarrollada en el lenguaje de programación Go, que permite administrar las operaciones básicas de una tienda en línea mediante un menú interactivo en consola.

El sistema está organizado en diferentes módulos para facilitar la administración de productos, clientes, inventario y pedidos.

## 2. Objetivo

Desarrollar un sistema de gestión de comercio electrónico aplicando conceptos de programación orientada a objetos, organización por paquetes, reutilización de código y manejo de errores.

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
- Control de versiones: Git.
- Repositorio: GitHub.

## 7. Ejecución del proyecto

Para ejecutar el sistema desde la terminal, se debe ingresar a la carpeta principal del proyecto y utilizar:

```bash
go run .
```

Para ejecutar las pruebas de los paquetes:

```bash
go test ./...
```

Para aplicar el formato al código:

```bash
go fmt ./...
```

## 8. Pruebas del sistema

Se implementaron pruebas unitarias en los paquetes de productos, clientes, inventario y pedidos para comprobar el funcionamiento de sus operaciones y validaciones.

Las pruebas se ejecutan mediante el comando `go test ./...`.

## 9. Consideraciones

El sistema almacena los registros en memoria durante la ejecución del programa. Por esta razón, los datos se reinician al cerrar la aplicación.

## 10. Conclusión

El desarrollo de este proyecto permitió aplicar conocimientos del lenguaje Go y fortalecer el uso de la programación orientada a objetos. La separación del sistema en paquetes facilita su organización, comprensión y mantenimiento, mientras que las pruebas permiten verificar el funcionamiento de sus principales operaciones.