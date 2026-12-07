package clientes

import "testing"

func TestNuevoCliente(t *testing.T) {
	c, err := NuevoCliente(1, "Fernanda", "fernanda@gmail.com", "0991234567")

	if err != nil {
		t.Fatalf("No se pudo crear el cliente: %v", err)
	}

	if c.Nombre() != "Fernanda" {
		t.Errorf("Nombre incorrecto")
	}

	if c.Correo() != "fernanda@gmail.com" {
		t.Errorf("Correo incorrecto")
	}
}

func TestClienteDatosVacios(t *testing.T) {
	_, err := NuevoCliente(1, "", "fernanda@gmail.com", "0991234567")

	if err == nil {
		t.Error("Se esperaba un error por nombre vacío")
	}
}

func TestActualizarCliente(t *testing.T) {
	c, err := NuevoCliente(1, "Fernanda", "fernanda@gmail.com", "0991234567")
	if err != nil {
		t.Fatal(err)
	}

	err = c.Actualizar("Ana", "ana@gmail.com", "0987654321")
	if err != nil {
		t.Fatalf("No se pudo actualizar: %v", err)
	}

	if c.Nombre() != "Ana" {
		t.Error("El nombre no se actualizó correctamente")
	}
}
