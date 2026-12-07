package inventario

import (
	"fmt"

	"ecommerce/productos"
)

// ConsultarInventario muestra todos los productos y sus existencias.
func ConsultarInventario(lista []*productos.Producto) {
	fmt.Println("\n--- INVENTARIO GENERAL ---")

	if len(lista) == 0 {
		fmt.Println("No hay productos registrados.")
		return
	}

	for _, p := range lista {
		fmt.Printf(
			"ID: %d | Producto: %s | Existencias: %d\n",
			p.ID(), p.Nombre(), p.Stock(),
		)
	}
}

// ConsultarExistencias busca las unidades disponibles de un producto.
func ConsultarExistencias(lista []*productos.Producto, id int) error {
	for _, p := range lista {
		if p.ID() == id {
			fmt.Printf(
				"Producto: %s | Stock disponible: %d\n",
				p.Nombre(), p.Stock(),
			)
			return nil
		}
	}

	return fmt.Errorf("producto no encontrado")
}

// AumentarStock incrementa las existencias de un producto.
func AumentarStock(lista []*productos.Producto, id, cantidad int) error {
	for _, p := range lista {
		if p.ID() == id {
			return p.AumentarStock(cantidad)
		}
	}

	return fmt.Errorf("producto no encontrado")
}

// ReducirStock descuenta unidades si existe suficiente inventario.
func ReducirStock(lista []*productos.Producto, id, cantidad int) error {
	for _, p := range lista {
		if p.ID() == id {
			return p.ReducirStock(cantidad)
		}
	}

	return fmt.Errorf("producto no encontrado")
}
