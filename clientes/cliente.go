package clientes

import "fmt"

// Cliente representa a una persona registrada en la tienda.
type Cliente struct {
	id       int
	nombre   string
	correo   string
	telefono string
}

// NuevoCliente crea un cliente y valida sus datos.
func NuevoCliente(id int, nombre, correo, telefono string) (*Cliente, error) {
	if id <= 0 {
		return nil, fmt.Errorf("el ID debe ser mayor que cero")
	}

	if nombre == "" || correo == "" || telefono == "" {
		return nil, fmt.Errorf("todos los campos son obligatorios")
	}

	return &Cliente{
		id:       id,
		nombre:   nombre,
		correo:   correo,
		telefono: telefono,
	}, nil
}

// Métodos para consultar los datos del cliente.
func (c *Cliente) ID() int {
	return c.id
}

func (c *Cliente) Nombre() string {
	return c.nombre
}

func (c *Cliente) Correo() string {
	return c.correo
}

func (c *Cliente) Telefono() string {
	return c.telefono
}

// Actualizar modifica los datos del cliente.
func (c *Cliente) Actualizar(nombre, correo, telefono string) error {
	if nombre == "" || correo == "" || telefono == "" {
		return fmt.Errorf("todos los campos son obligatorios")
	}

	c.nombre = nombre
	c.correo = correo
	c.telefono = telefono

	return nil
}

// MostrarInformacion devuelve los datos del cliente.
func (c *Cliente) MostrarInformacion() string {
	return fmt.Sprintf(
		"Cliente: %s | Correo: %s | Telefono: %s",
		c.nombre, c.correo, c.telefono,
	)
}
