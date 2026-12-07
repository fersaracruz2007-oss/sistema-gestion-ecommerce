package inventario

import (
	"testing"

	"ecommerce/productos"
)

func TestAumentarStock(t *testing.T) {
	p, err := productos.NuevoProducto(1, "Camiseta", 15, 10)
	if err != nil {
		t.Fatal(err)
	}

	lista := []*productos.Producto{p}

	err = AumentarStock(lista, 1, 5)
	if err != nil {
		t.Fatalf("No se pudo aumentar el stock: %v", err)
	}

	if p.Stock() != 15 {
		t.Errorf("Se esperaba stock 15, se obtuvo %d", p.Stock())
	}
}

func TestReducirStock(t *testing.T) {
	p, err := productos.NuevoProducto(1, "Camiseta", 15, 10)
	if err != nil {
		t.Fatal(err)
	}

	lista := []*productos.Producto{p}

	err = ReducirStock(lista, 1, 3)
	if err != nil {
		t.Fatalf("No se pudo reducir el stock: %v", err)
	}

	if p.Stock() != 7 {
		t.Errorf("Se esperaba stock 7, se obtuvo %d", p.Stock())
	}
}

func TestProductoNoEncontrado(t *testing.T) {
	lista := []*productos.Producto{}

	err := AumentarStock(lista, 99, 5)

	if err == nil {
		t.Error("Se esperaba un error por producto inexistente")
	}
}
