package productos

import "fmt"

// Producto representa un artículo disponible en la tienda.
type Producto struct {
	id     int
	nombre string
	precio float64
	stock  int
}

// NuevoProducto crea un producto y valida sus datos.
func NuevoProducto(id int, nombre string, precio float64, stock int) (*Producto, error) {
	if id <= 0 {
		return nil, fmt.Errorf("el ID debe ser mayor que cero")
	}

	if nombre == "" {
		return nil, fmt.Errorf("el nombre del producto es obligatorio")
	}

	if precio <= 0 {
		return nil, fmt.Errorf("el precio debe ser mayor que cero")
	}

	if stock < 0 {
		return nil, fmt.Errorf("el stock no puede ser negativo")
	}

	return &Producto{
		id:     id,
		nombre: nombre,
		precio: precio,
		stock:  stock,
	}, nil
}

// Métodos para consultar los datos del producto.
func (p *Producto) ID() int {
	return p.id
}

func (p *Producto) Nombre() string {
	return p.nombre
}

func (p *Producto) Precio() float64 {
	return p.precio
}

func (p *Producto) Stock() int {
	return p.stock
}

// Actualizar modifica los datos del producto después de validarlos.
func (p *Producto) Actualizar(nombre string, precio float64, stock int) error {
	if nombre == "" {
		return fmt.Errorf("el nombre es obligatorio")
	}

	if precio <= 0 {
		return fmt.Errorf("el precio debe ser mayor que cero")
	}

	if stock < 0 {
		return fmt.Errorf("el stock no puede ser negativo")
	}

	p.nombre = nombre
	p.precio = precio
	p.stock = stock

	return nil
}

// AumentarStock incrementa las existencias del producto.
func (p *Producto) AumentarStock(cantidad int) error {
	if cantidad <= 0 {
		return fmt.Errorf("la cantidad debe ser mayor que cero")
	}

	p.stock += cantidad
	return nil
}

// ReducirStock descuenta existencias si hay unidades suficientes.
func (p *Producto) ReducirStock(cantidad int) error {
	if cantidad <= 0 {
		return fmt.Errorf("la cantidad debe ser mayor que cero")
	}

	if cantidad > p.stock {
		return fmt.Errorf("stock insuficiente")
	}

	p.stock -= cantidad
	return nil
}

// MostrarInformacion devuelve los datos del producto.
func (p *Producto) MostrarInformacion() string {
	return fmt.Sprintf(
		"ID: %d | Nombre: %s | Precio: $%.2f | Stock: %d",
		p.id, p.nombre, p.precio, p.stock,
	)
}
