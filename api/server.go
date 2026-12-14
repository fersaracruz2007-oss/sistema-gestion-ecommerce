package api

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"ecommerce/clientes"
	"ecommerce/pedidos"
	"ecommerce/productos"
)

// Servidor administra los datos y las rutas de la API.

type Servidor struct {
	mu        sync.RWMutex
	productos []*productos.Producto
	clientes  []*clientes.Cliente
	pedidos   []*pedidos.Pedido
}

// Respuesta representa el formato de respuesta de la API.
type Respuesta struct {
	Mensaje string `json:"mensaje"`
	Estado  string `json:"estado"`
}

// responderJSON envía información en formato JSON.
func responderJSON(w http.ResponseWriter, codigo int, datos interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)

	if err := json.NewEncoder(w).Encode(datos); err != nil {
		log.Println("Error al generar JSON:", err)
	}
}

// verificarServidor comprueba que la API esté funcionando.
func verificarServidor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		responderJSON(w, http.StatusMethodNotAllowed, Respuesta{
			Mensaje: "Método no permitido",
			Estado:  "error",
		})
		return
	}

	responderJSON(w, http.StatusOK, Respuesta{
		Mensaje: "API REST del sistema E-commerce funcionando correctamente",
		Estado:  "exito",
	})
}

// Iniciar configura las rutas e inicia el servidor.
func Iniciar() {
	servidor := &Servidor{
		productos: make([]*productos.Producto, 0),
		clientes:  make([]*clientes.Cliente, 0),
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/salud", verificarServidor)
	mux.HandleFunc("/api/productos", servidor.manejarProductos)
	mux.HandleFunc("/api/productos/", servidor.manejarProductoPorID)
	mux.HandleFunc("/api/clientes", servidor.manejarClientes)
	mux.HandleFunc("/api/inventario", servidor.manejarInventario)
	mux.HandleFunc("/api/inventario/", servidor.manejarInventarioPorID)
	mux.HandleFunc("/api/pedidos", servidor.manejarPedidos)

	log.Println("Servidor E-commerce iniciado en http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
