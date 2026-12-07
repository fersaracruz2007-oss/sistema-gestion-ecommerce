package pedidos

import (
	"fmt"
	"time"

	"ecommerce/clientes"
	"ecommerce/productos"
)

// Pedido representa una compra realizada en la tienda.
type Pedido struct {
	id             int
	clienteNombre  string
	productoNombre string
	cantidad       int
	total          float64
	fecha          string
}

// NuevoPedido crea un pedido y descuenta las existencias.
func NuevoPedido(
	id int,
	cliente *clientes.Cliente,
	producto *productos.Producto,
	cantidad int,
) (*Pedido, error) {

	if id <= 0 {
		return nil, fmt.Errorf("el ID del pedido debe ser mayor que cero")
	}

	if cliente == nil || producto == nil {
		return nil, fmt.Errorf("el cliente y el producto son obligatorios")
	}

	if cantidad <= 0 {
		return nil, fmt.Errorf("la cantidad debe ser mayor que cero")
	}

	if producto.Stock() < cantidad {
		return nil, fmt.Errorf("stock insuficiente")
	}

	total := producto.Precio() * float64(cantidad)

	// Se descuentan las existencias mediante el método del producto.
	err := producto.ReducirStock(cantidad)
	if err != nil {
		return nil, err
	}

	nuevo := &Pedido{
		id:             id,
		clienteNombre:  cliente.Nombre(),
		productoNombre: producto.Nombre(),
		cantidad:       cantidad,
		total:          total,
		fecha:          time.Now().Format("02/01/2006 15:04"),
	}

	return nuevo, nil
}

// Métodos para consultar los datos del pedido.
func (p *Pedido) ID() int {
	return p.id
}

func (p *Pedido) ClienteNombre() string {
	return p.clienteNombre
}

func (p *Pedido) ProductoNombre() string {
	return p.productoNombre
}

func (p *Pedido) Cantidad() int {
	return p.cantidad
}

func (p *Pedido) Total() float64 {
	return p.total
}

func (p *Pedido) Fecha() string {
	return p.fecha
}

// MostrarInformacion presenta los detalles del pedido.
func (p *Pedido) MostrarInformacion() {
	fmt.Printf(
		"Pedido: %d | Cliente: %s | Producto: %s | Cantidad: %d | Total: $%.2f | Fecha: %s\n",
		p.id,
		p.clienteNombre,
		p.productoNombre,
		p.cantidad,
		p.total,
		p.fecha,
	)
}
