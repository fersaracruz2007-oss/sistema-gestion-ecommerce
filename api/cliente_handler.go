package api

import (
	"encoding/json"
	"net/http"

	"ecommerce/clientes"
)

// DatosCliente representa los datos recibidos en JSON.
type DatosCliente struct {
	Nombre   string `json:"nombre"`
	Correo   string `json:"correo"`
	Telefono string `json:"telefono"`
}

// ClienteJSON representa los datos enviados al cliente.
type ClienteJSON struct {
	ID       int    `json:"id"`
	Nombre   string `json:"nombre"`
	Correo   string `json:"correo"`
	Telefono string `json:"telefono"`
}

// manejarClientes permite consultar y registrar clientes.
func (s *Servidor) manejarClientes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		s.mu.RLock()

		lista := make([]ClienteJSON, 0, len(s.clientes))

		for _, c := range s.clientes {
			lista = append(lista, ClienteJSON{
				ID:       c.ID(),
				Nombre:   c.Nombre(),
				Correo:   c.Correo(),
				Telefono: c.Telefono(),
			})
		}

		s.mu.RUnlock()

		responderJSON(w, http.StatusOK, lista)

	case http.MethodPost:
		var datos DatosCliente

		if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
			responderJSON(w, http.StatusBadRequest, Respuesta{
				Mensaje: "Los datos JSON no son válidos",
				Estado:  "error",
			})
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()

		id := 1

		for _, c := range s.clientes {
			if c.ID() >= id {
				id = c.ID() + 1
			}
		}

		nuevo, err := clientes.NuevoCliente(
			id,
			datos.Nombre,
			datos.Correo,
			datos.Telefono,
		)

		if err != nil {
			responderJSON(w, http.StatusBadRequest, Respuesta{
				Mensaje: err.Error(),
				Estado:  "error",
			})
			return
		}

		s.clientes = append(s.clientes, nuevo)

		responderJSON(w, http.StatusCreated, ClienteJSON{
			ID:       nuevo.ID(),
			Nombre:   nuevo.Nombre(),
			Correo:   nuevo.Correo(),
			Telefono: nuevo.Telefono(),
		})

	default:
		responderJSON(w, http.StatusMethodNotAllowed, Respuesta{
			Mensaje: "Método no permitido",
			Estado:  "error",
		})
	}
}
