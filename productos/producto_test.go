package productos

import "testing"

func TestNuevoProducto(t *testing.T) {
	p, err := NuevoProducto(1, "Camiseta", 15, 10)

	if err != nil {
		t.Fatalf("No se pudo crear el producto: %v", err)
	}

	if p.Nombre() != "Camiseta" {
		t.Errorf("Nombre incorrecto")
	}

	if p.Precio() != 15 {
		t.Errorf("Precio incorrecto")
	}

	if p.Stock() != 10 {
		t.Errorf("Stock incorrecto")
	}
}

func TestProductoPrecioInvalido(t *testing.T) {
	_, err := NuevoProducto(1, "Camiseta", -15, 10)

	if err == nil {
		t.Error("Se esperaba un error por precio inválido")
	}
}

func TestReducirStock(t *testing.T) {
	p, err := NuevoProducto(1, "Camiseta", 15, 10)

	if err != nil {
		t.Fatal(err)
	}

	err = p.ReducirStock(3)

	if err != nil {
		t.Fatalf("No se pudo reducir el stock: %v", err)
	}

	if p.Stock() != 7 {
		t.Errorf("Se esperaba stock 7, se obtuvo %d", p.Stock())
	}
}

func TestStockInsuficiente(t *testing.T) {
	p, err := NuevoProducto(1, "Camiseta", 15, 10)

	if err != nil {
		t.Fatal(err)
	}

	err = p.ReducirStock(15)

	if err == nil {
		t.Error("Se esperaba un error por stock insuficiente")
	}

	if p.Stock() != 10 {
		t.Error("El stock no debería haberse modificado")
	}
}
