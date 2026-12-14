package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"ecommerce/productos"
)

// DatosProducto representa los datos recibidos en formato JSON.
type DatosProducto struct {
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

// ProductoJSON representa los datos que se enviarán al cliente.
type ProductoJSON struct {
	ID     int     `json:"id"`
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

// manejarProductos permite consultar y registrar productos.
func (s *Servidor) manejarProductos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		s.mu.RLock()
		lista := make([]ProductoJSON, 0, len(s.productos))

		for _, p := range s.productos {
			lista = append(lista, ProductoJSON{
				ID:     p.ID(),
				Nombre: p.Nombre(),
				Precio: p.Precio(),
				Stock:  p.Stock(),
			})
		}
		s.mu.RUnlock()

		responderJSON(w, http.StatusOK, lista)

	case http.MethodPost:
		var datos DatosProducto

		if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
			responderJSON(w, http.StatusBadRequest, Respuesta{
				Mensaje: "Los datos JSON no son válidos",
				Estado:  "error",
			})
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()

		// Generar automáticamente el siguiente ID.
		id := 1
		for _, p := range s.productos {
			if p.ID() >= id {
				id = p.ID() + 1
			}
		}

		nuevo, err := productos.NuevoProducto(
			id, datos.Nombre, datos.Precio, datos.Stock,
		)

		if err != nil {
			responderJSON(w, http.StatusBadRequest, Respuesta{
				Mensaje: err.Error(),
				Estado:  "error",
			})
			return
		}

		s.productos = append(s.productos, nuevo)

		responderJSON(w, http.StatusCreated, ProductoJSON{
			ID:     nuevo.ID(),
			Nombre: nuevo.Nombre(),
			Precio: nuevo.Precio(),
			Stock:  nuevo.Stock(),
		})

	default:
		responderJSON(w, http.StatusMethodNotAllowed, Respuesta{
			Mensaje: "Método no permitido",
			Estado:  "error",
		})
	}
}

// manejarProductoPorID permite actualizar o eliminar un producto.
func (s *Servidor) manejarProductoPorID(w http.ResponseWriter, r *http.Request) {
	textoID := strings.TrimPrefix(r.URL.Path, "/api/productos/")
	id, err := strconv.Atoi(textoID)

	if err != nil || id <= 0 {
		responderJSON(w, http.StatusBadRequest, Respuesta{
			Mensaje: "ID de producto inválido",
			Estado:  "error",
		})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	indice := -1

	for i, p := range s.productos {
		if p.ID() == id {
			indice = i
			break
		}
	}

	if indice == -1 {
		responderJSON(w, http.StatusNotFound, Respuesta{
			Mensaje: "Producto no encontrado",
			Estado:  "error",
		})
		return
	}

	switch r.Method {

	case http.MethodPut:
		var datos DatosProducto

		if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
			responderJSON(w, http.StatusBadRequest, Respuesta{
				Mensaje: "Los datos JSON no son válidos",
				Estado:  "error",
			})
			return
		}

		err := s.productos[indice].Actualizar(
			datos.Nombre, datos.Precio, datos.Stock,
		)

		if err != nil {
			responderJSON(w, http.StatusBadRequest, Respuesta{
				Mensaje: err.Error(),
				Estado:  "error",
			})
			return
		}

		p := s.productos[indice]

		responderJSON(w, http.StatusOK, ProductoJSON{
			ID:     p.ID(),
			Nombre: p.Nombre(),
			Precio: p.Precio(),
			Stock:  p.Stock(),
		})

	case http.MethodDelete:
		s.productos = append(
			s.productos[:indice],
			s.productos[indice+1:]...,
		)

		responderJSON(w, http.StatusOK, Respuesta{
			Mensaje: "Producto eliminado correctamente",
			Estado:  "exito",
		})

	default:
		responderJSON(w, http.StatusMethodNotAllowed, Respuesta{
			Mensaje: "Método no permitido",
			Estado:  "error",
		})
	}
}
