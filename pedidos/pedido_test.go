package pedidos

import (
	"testing"

	"ecommerce/clientes"
	"ecommerce/productos"
)

func TestNuevoPedido(t *testing.T) {
	cliente, err := clientes.NuevoCliente(
		1, "Fernanda", "fernanda@gmail.com", "0991234567",
	)
	if err != nil {
		t.Fatal(err)
	}

	producto, err := productos.NuevoProducto(1, "Camiseta", 15, 10)
	if err != nil {
		t.Fatal(err)
	}

	pedido, err := NuevoPedido(1, cliente, producto, 2)
	if err != nil {
		t.Fatalf("No se pudo crear el pedido: %v", err)
	}

	if pedido.Total() != 30 {
		t.Errorf("Se esperaba total 30, se obtuvo %.2f", pedido.Total())
	}

	if producto.Stock() != 8 {
		t.Errorf("Se esperaba stock 8, se obtuvo %d", producto.Stock())
	}
}

func TestPedidoStockInsuficiente(t *testing.T) {
	cliente, err := clientes.NuevoCliente(
		1, "Fernanda", "fernanda@gmail.com", "0991234567",
	)
	if err != nil {
		t.Fatal(err)
	}

	producto, err := productos.NuevoProducto(1, "Camiseta", 15, 5)
	if err != nil {
		t.Fatal(err)
	}

	_, err = NuevoPedido(1, cliente, producto, 10)

	if err == nil {
		t.Error("Se esperaba un error por stock insuficiente")
	}

	if producto.Stock() != 5 {
		t.Error("El stock no debería haberse modificado")
	}
}

func TestPedidoCantidadInvalida(t *testing.T) {
	cliente, err := clientes.NuevoCliente(
		1, "Fernanda", "fernanda@gmail.com", "0991234567",
	)
	if err != nil {
		t.Fatal(err)
	}

	producto, err := productos.NuevoProducto(1, "Camiseta", 15, 10)
	if err != nil {
		t.Fatal(err)
	}

	_, err = NuevoPedido(1, cliente, producto, -2)

	if err == nil {
		t.Error("Se esperaba un error por cantidad inválida")
	}
}
