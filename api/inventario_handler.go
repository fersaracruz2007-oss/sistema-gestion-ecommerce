package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"ecommerce/inventario"
)

// DatosStock representa la cantidad que se desea modificar.
type DatosStock struct {
	Cantidad int `json:"cantidad"`
}

// manejarInventario consulta el inventario general.
func (s *Servidor) manejarInventario(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		defer s.mu.RUnlock()

		var lista []ProductoJSON

		for _, p := range s.productos {
			lista = append(lista, ProductoJSON{
				ID:     p.ID(),
				Nombre: p.Nombre(),
				Precio: p.Precio(),
				Stock:  p.Stock(),
			})
		}

		responderJSON(w, http.StatusOK, lista)

	default:
		responderJSON(w, http.StatusMethodNotAllowed,
			Respuesta{Mensaje: "Método no permitido", Estado: "error"})
	}
}

// manejarInventarioPorID consulta o modifica el stock de un producto.
func (s *Servidor) manejarInventarioPorID(w http.ResponseWriter, r *http.Request) {
	partes := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

	if len(partes) < 3 || partes[0] != "api" || partes[1] != "inventario" {
		responderJSON(w, http.StatusBadRequest,
			Respuesta{Mensaje: "Ruta inválida", Estado: "error"})
		return
	}

	id, err := strconv.Atoi(partes[2])
	if err != nil || id <= 0 {
		responderJSON(w, http.StatusBadRequest,
			Respuesta{Mensaje: "ID inválido", Estado: "error"})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Buscar el producto.
	var existe bool
	for _, p := range s.productos {
		if p.ID() == id {
			existe = true
			break
		}
	}

	if !existe {
		responderJSON(w, http.StatusNotFound,
			Respuesta{Mensaje: "Producto no encontrado", Estado: "error"})
		return
	}

	// Consultar existencias.
	if len(partes) == 3 && r.Method == http.MethodGet {
		for _, p := range s.productos {
			if p.ID() == id {
				responderJSON(w, http.StatusOK, ProductoJSON{
					ID: p.ID(), Nombre: p.Nombre(),
					Precio: p.Precio(), Stock: p.Stock(),
				})
				return
			}
		}
	}

	// Aumentar o reducir existencias.
	if len(partes) != 4 || r.Method != http.MethodPut {
		responderJSON(w, http.StatusMethodNotAllowed,
			Respuesta{Mensaje: "Método o ruta no permitidos", Estado: "error"})
		return
	}

	var datos DatosStock
	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		responderJSON(w, http.StatusBadRequest,
			Respuesta{Mensaje: "JSON inválido", Estado: "error"})
		return
	}

	if datos.Cantidad <= 0 {
		responderJSON(w, http.StatusBadRequest,
			Respuesta{Mensaje: "La cantidad debe ser mayor que cero", Estado: "error"})
		return
	}

	var resultado error

	switch partes[3] {
	case "aumentar":
		resultado = inventario.AumentarStock(s.productos, id, datos.Cantidad)
	case "reducir":
		resultado = inventario.ReducirStock(s.productos, id, datos.Cantidad)
	default:
		responderJSON(w, http.StatusBadRequest,
			Respuesta{Mensaje: "Acción de inventario desconocida", Estado: "error"})
		return
	}

	if resultado != nil {
		responderJSON(w, http.StatusBadRequest,
			Respuesta{Mensaje: resultado.Error(), Estado: "error"})
		return
	}

	responderJSON(w, http.StatusOK,
		Respuesta{Mensaje: "Inventario actualizado correctamente", Estado: "exito"})
}
