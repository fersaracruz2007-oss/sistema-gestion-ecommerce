package api

import (
	"encoding/json"
	"net/http"

	"ecommerce/pedidos"
)

// DatosPedido contiene la información necesaria para registrar una compra.
type DatosPedido struct {
	IDCliente  int `json:"id_cliente"`
	IDProducto int `json:"id_producto"`
	Cantidad   int `json:"cantidad"`
}

// PedidoJSON representa la información que se enviará en formato JSON.
type PedidoJSON struct {
	ID       int     `json:"id"`
	Cliente  string  `json:"cliente"`
	Producto string  `json:"producto"`
	Cantidad int     `json:"cantidad"`
	Total    float64 `json:"total"`
	Fecha    string  `json:"fecha"`
}

// manejarPedidos consulta o registra pedidos.
func (s *Servidor) manejarPedidos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		s.mu.RLock()
		defer s.mu.RUnlock()

		lista := make([]PedidoJSON, 0)

		for _, p := range s.pedidos {
			lista = append(lista, PedidoJSON{
				ID:       p.ID(),
				Cliente:  p.ClienteNombre(),
				Producto: p.ProductoNombre(),
				Cantidad: p.Cantidad(),
				Total:    p.Total(),
				Fecha:    p.Fecha(),
			})
		}

		responderJSON(w, http.StatusOK, lista)

	case http.MethodPost:
		var datos DatosPedido

		if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
			responderJSON(w, http.StatusBadRequest,
				Respuesta{Mensaje: "JSON inválido", Estado: "error"})
			return
		}

		if datos.IDCliente <= 0 || datos.IDProducto <= 0 || datos.Cantidad <= 0 {
			responderJSON(w, http.StatusBadRequest,
				Respuesta{Mensaje: "Los IDs y la cantidad deben ser mayores que cero", Estado: "error"})
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()

		// Buscar el cliente.
		var clienteEncontrado = -1
		for i, c := range s.clientes {
			if c.ID() == datos.IDCliente {
				clienteEncontrado = i
				break
			}
		}

		if clienteEncontrado == -1 {
			responderJSON(w, http.StatusNotFound,
				Respuesta{Mensaje: "Cliente no encontrado", Estado: "error"})
			return
		}

		// Buscar el producto.
		var productoEncontrado = -1
		for i, p := range s.productos {
			if p.ID() == datos.IDProducto {
				productoEncontrado = i
				break
			}
		}

		if productoEncontrado == -1 {
			responderJSON(w, http.StatusNotFound,
				Respuesta{Mensaje: "Producto no encontrado", Estado: "error"})
			return
		}

		// Generar el siguiente ID del pedido.
		id := 1
		for _, p := range s.pedidos {
			if p.ID() >= id {
				id = p.ID() + 1
			}
		}

		// Crear el pedido y descontar el stock.
		nuevoPedido, err := pedidos.NuevoPedido(
			id,
			s.clientes[clienteEncontrado],
			s.productos[productoEncontrado],
			datos.Cantidad,
		)

		if err != nil {
			responderJSON(w, http.StatusBadRequest,
				Respuesta{Mensaje: err.Error(), Estado: "error"})
			return
		}

		s.pedidos = append(s.pedidos, nuevoPedido)

		responderJSON(w, http.StatusCreated,
			PedidoJSON{
				ID:       nuevoPedido.ID(),
				Cliente:  nuevoPedido.ClienteNombre(),
				Producto: nuevoPedido.ProductoNombre(),
				Cantidad: nuevoPedido.Cantidad(),
				Total:    nuevoPedido.Total(),
				Fecha:    nuevoPedido.Fecha(),
			})

	default:
		responderJSON(w, http.StatusMethodNotAllowed,
			Respuesta{Mensaje: "Método no permitido", Estado: "error"})
	}
}
