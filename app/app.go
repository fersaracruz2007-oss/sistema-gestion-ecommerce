package app

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"ecommerce/clientes"
	"ecommerce/inventario"
	"ecommerce/pedidos"
	"ecommerce/productos"
)

// Informacion define un comportamiento compartido.
type Informacion interface {
	MostrarInformacion() string
}

// mostrarInformacion demuestra el uso del polimorfismo.
func mostrarInformacion(elementos []Informacion) {
	for _, elemento := range elementos {
		fmt.Println(elemento.MostrarInformacion())
	}
}

var _ Informacion = (*productos.Producto)(nil)
var _ Informacion = (*clientes.Cliente)(nil)
var lector = bufio.NewReader(os.Stdin)

var ultimoIDProducto int
var ultimoIDCliente int

func siguienteIDProducto(lista []*productos.Producto) int {
	for _, p := range lista {
		if p.ID() > ultimoIDProducto {
			ultimoIDProducto = p.ID()
		}
	}

	ultimoIDProducto++
	return ultimoIDProducto
}

func siguienteIDCliente(lista []*clientes.Cliente) int {
	for _, c := range lista {
		if c.ID() > ultimoIDCliente {
			ultimoIDCliente = c.ID()
		}
	}

	ultimoIDCliente++
	return ultimoIDCliente
}

func leerTexto(mensaje string) string {
	fmt.Print(mensaje)
	texto, _ := lector.ReadString('\n')
	return strings.TrimSpace(texto)
}

func leerEntero(mensaje string) (int, error) {
	texto := leerTexto(mensaje)
	return strconv.Atoi(texto)
}

func leerDecimal(mensaje string) (float64, error) {
	texto := leerTexto(mensaje)
	return strconv.ParseFloat(texto, 64)
}

func mostrarError(err error) {
	if err != nil {
		fmt.Println("Error:", err)
	}
}

func menuProductos(lista *[]*productos.Producto) {
	for {
		fmt.Println("\n--- GESTION DE PRODUCTOS ---")
		fmt.Println("1. Registrar producto")
		fmt.Println("2. Mostrar productos")
		fmt.Println("3. Buscar producto")
		fmt.Println("4. Actualizar producto")
		fmt.Println("5. Eliminar producto")
		fmt.Println("6. Volver")

		opcion := leerTexto("Seleccione una opcion: ")

		switch opcion {
		case "1":
			id := siguienteIDProducto(*lista)
			nombre := leerTexto("Nombre: ")

			precio, err := leerDecimal("Precio: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			stock, err := leerEntero("Stock: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			nuevo, err := productos.NuevoProducto(id, nombre, precio, stock)
			if err != nil {
				mostrarError(err)
				continue
			}

			*lista = append(*lista, nuevo)
			fmt.Println("Producto registrado correctamente.")

		case "2":
			if len(*lista) == 0 {
				fmt.Println("No hay productos registrados.")
				continue
			}

			elementos := make([]Informacion, 0, len(*lista))
			for _, p := range *lista {
				elementos = append(elementos, p)
			}
			mostrarInformacion(elementos)

		case "3":
			id, err := leerEntero("ID del producto: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			encontrado := false
			for _, p := range *lista {
				if p.ID() == id {
					fmt.Println(p.MostrarInformacion())
					encontrado = true
					break
				}
			}
			if !encontrado {
				fmt.Println("Producto no encontrado.")
			}

		case "4":
			id, err := leerEntero("ID del producto: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			encontrado := false
			for _, p := range *lista {
				if p.ID() == id {
					nombre := leerTexto("Nuevo nombre: ")
					precio, err := leerDecimal("Nuevo precio: ")
					if err != nil {
						mostrarError(err)
						break
					}

					stock, err := leerEntero("Nuevo stock: ")
					if err != nil {
						mostrarError(err)
						break
					}

					mostrarError(p.Actualizar(nombre, precio, stock))
					encontrado = true
					break
				}
			}
			if !encontrado {
				fmt.Println("Producto no encontrado.")
			}

		case "5":
			if len(*lista) == 0 {
				fmt.Println("No hay productos registrados.")
				continue
			}

			fmt.Println("\n--- PRODUCTOS DISPONIBLES ---")

			for _, p := range *lista {
				fmt.Printf("ID: %d | %s\n", p.ID(), p.MostrarInformacion())
			}

			id, err := leerEntero("ID del producto a eliminar: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			eliminado := false

			for i, p := range *lista {
				if p.ID() == id {
					*lista = append((*lista)[:i], (*lista)[i+1:]...)
					fmt.Println("Producto eliminado correctamente.")
					eliminado = true
					break
				}
			}

			if !eliminado {
				fmt.Println("Producto no encontrado.")
			}

		case "6":
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

func menuClientes(lista *[]*clientes.Cliente) {
	for {
		fmt.Println("\n--- GESTION DE CLIENTES ---")
		fmt.Println("1. Registrar cliente")
		fmt.Println("2. Mostrar clientes")
		fmt.Println("3. Buscar cliente")
		fmt.Println("4. Actualizar cliente")
		fmt.Println("5. Volver")

		opcion := leerTexto("Seleccione una opcion: ")

		switch opcion {
		case "1":
			id := siguienteIDCliente(*lista)
			nombre := leerTexto("Nombre: ")
			correo := leerTexto("Correo: ")
			telefono := leerTexto("Telefono: ")

			nuevo, err := clientes.NuevoCliente(id, nombre, correo, telefono)
			if err != nil {
				mostrarError(err)
				continue
			}

			*lista = append(*lista, nuevo)
			fmt.Println("Cliente registrado correctamente.")

		case "2":
			if len(*lista) == 0 {
				fmt.Println("No hay clientes registrados.")
				continue
			}
			fmt.Println("\n--- LISTA DE CLIENTES ---")

			for _, c := range *lista {
				fmt.Printf(
					"ID: %d | %s\n",
					c.ID(),
					c.MostrarInformacion(),
				)
			}

		case "3":
			if len(*lista) == 0 {
				fmt.Println("No hay clientes registrados.")
				continue
			}

			fmt.Println("\n--- CLIENTES DISPONIBLES ---")
			for _, c := range *lista {
				fmt.Printf("ID: %d | %s\n", c.ID(), c.MostrarInformacion())
			}

			id, err := leerEntero("ID del cliente: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			encontrado := false
			for _, c := range *lista {
				if c.ID() == id {
					fmt.Println(c.MostrarInformacion())
					encontrado = true
					break
				}
			}
			if !encontrado {
				fmt.Println("Cliente no encontrado.")
			}

		case "4":
			if len(*lista) == 0 {
				fmt.Println("No hay clientes registrados.")
				continue
			}

			fmt.Println("\n--- CLIENTES DISPONIBLES ---")
			for _, c := range *lista {
				fmt.Printf("ID: %d | %s\n", c.ID(), c.MostrarInformacion())
			}

			id, err := leerEntero("ID del cliente: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			encontrado := false
			for _, c := range *lista {
				if c.ID() == id {
					nombre := leerTexto("Nuevo nombre: ")
					correo := leerTexto("Nuevo correo: ")
					telefono := leerTexto("Nuevo telefono: ")

					mostrarError(c.Actualizar(nombre, correo, telefono))
					encontrado = true
					break
				}
			}
			if !encontrado {
				fmt.Println("Cliente no encontrado.")
			}

		case "5":
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

func menuInventario(lista []*productos.Producto) {
	for {
		fmt.Println("\n--- GESTION DE INVENTARIO ---")
		fmt.Println("1. Consultar inventario")
		fmt.Println("2. Consultar existencias")
		fmt.Println("3. Aumentar stock")
		fmt.Println("4. Reducir stock")
		fmt.Println("5. Volver")

		opcion := leerTexto("Seleccione una opcion: ")

		switch opcion {
		case "1":
			inventario.ConsultarInventario(lista)

		case "2":
			id, err := leerEntero("ID del producto: ")
			if err != nil {
				mostrarError(err)
				continue
			}
			mostrarError(inventario.ConsultarExistencias(lista, id))

		case "3":
			id, err := leerEntero("ID del producto: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			cantidad, err := leerEntero("Cantidad a agregar: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			err = inventario.AumentarStock(lista, id, cantidad)
			if err == nil {
				fmt.Println("Stock actualizado correctamente.")
			} else {
				mostrarError(err)
			}

		case "4":
			id, err := leerEntero("ID del producto: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			cantidad, err := leerEntero("Cantidad a retirar: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			err = inventario.ReducirStock(lista, id, cantidad)
			if err == nil {
				fmt.Println("Stock actualizado correctamente.")
			} else {
				mostrarError(err)
			}

		case "5":
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

func menuPedidos(
	lista *[]*pedidos.Pedido,
	productosDisponibles []*productos.Producto,
	clientesDisponibles []*clientes.Cliente,
) {
	for {
		fmt.Println("\n--- GESTION DE PEDIDOS ---")
		fmt.Println("1. Registrar pedido")
		fmt.Println("2. Mostrar pedidos")
		fmt.Println("3. Volver")

		opcion := leerTexto("Seleccione una opcion: ")

		switch opcion {
		case "1":
			if len(clientesDisponibles) == 0 || len(productosDisponibles) == 0 {
				fmt.Println("Registre primero un cliente y un producto.")
				continue
			}

			fmt.Println("\n--- CLIENTES DISPONIBLES ---")
			for _, c := range clientesDisponibles {
				fmt.Printf("ID: %d | %s\n", c.ID(), c.MostrarInformacion())
			}

			idCliente, err := leerEntero("ID del cliente: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			var cliente *clientes.Cliente
			for _, c := range clientesDisponibles {
				if c.ID() == idCliente {
					cliente = c
					break
				}
			}

			if cliente == nil {
				fmt.Println("Cliente no encontrado.")
				continue
			}

			fmt.Println("\n--- PRODUCTOS DISPONIBLES ---")
			for _, p := range productosDisponibles {
				fmt.Printf("ID: %d | %s\n", p.ID(), p.MostrarInformacion())
			}

			idProducto, err := leerEntero("ID del producto: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			var producto *productos.Producto
			for _, p := range productosDisponibles {
				if p.ID() == idProducto {
					producto = p
					break
				}
			}

			if producto == nil {
				fmt.Println("Producto no encontrado.")
				continue
			}

			cantidad, err := leerEntero("Cantidad: ")
			if err != nil {
				mostrarError(err)
				continue
			}

			nuevo, err := pedidos.NuevoPedido(
				len(*lista)+1, cliente, producto, cantidad,
			)
			if err != nil {
				mostrarError(err)
				continue
			}

			*lista = append(*lista, nuevo)
			fmt.Println("Pedido registrado correctamente.")
			nuevo.MostrarInformacion()

		case "2":
			if len(*lista) == 0 {
				fmt.Println("No hay pedidos registrados.")
				continue
			}

			for _, p := range *lista {
				p.MostrarInformacion()
			}

		case "3":
			return

		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

func Iniciar() {
	listaProductos := []*productos.Producto{}
	listaClientes := []*clientes.Cliente{}
	listaPedidos := []*pedidos.Pedido{}

	for {
		fmt.Println("\n================================")
		fmt.Println("      SISTEMA DE E-COMMERCE")
		fmt.Println("================================")
		fmt.Println("1. Gestionar productos")
		fmt.Println("2. Gestionar clientes")
		fmt.Println("3. Gestionar inventario")
		fmt.Println("4. Gestionar pedidos y ventas")
		fmt.Println("5. Salir")
		fmt.Println("================================")

		opcion := leerTexto("Seleccione una opcion: ")

		switch opcion {
		case "1":
			menuProductos(&listaProductos)
		case "2":
			menuClientes(&listaClientes)
		case "3":
			menuInventario(listaProductos)
		case "4":
			menuPedidos(&listaPedidos, listaProductos, listaClientes)
		case "5":
			fmt.Println("Gracias por utilizar nuestro sistema.")
			return
		default:
			fmt.Println("Opcion no valida.")
		}
	}
}
