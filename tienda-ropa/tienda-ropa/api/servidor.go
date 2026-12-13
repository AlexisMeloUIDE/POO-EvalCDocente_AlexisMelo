// Package api expone los servicios web REST en formato JSON del sistema tienda-ropa,
// protegiendo el estado compartido en memoria mediante sync.RWMutex.
package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"tienda-ropa/facturacion"
	"tienda-ropa/inventario"
	"tienda-ropa/reportes"
	"tienda-ropa/venta"
)

// TiendaServer encapsula el estado compartido de la aplicación y su cerrojo de concurrencia.
type TiendaServer struct {
	mu          sync.RWMutex
	inv         *inventario.Inventario
	rep         *reportes.ReporteGeneral
	contadorVta int
}

// NewTiendaServer construye el servidor web conectando el inventario y el gestor de reportes.
func NewTiendaServer(inv *inventario.Inventario, rep *reportes.ReporteGeneral) *TiendaServer {
	return &TiendaServer{
		inv: inv,
		rep: rep,
	}
}

// Handler registra los 10 endpoints REST JSON sobre el enrutador estándar http.ServeMux.
func (s *TiendaServer) Handler() http.Handler {
	mux := http.NewServeMux()

	// Gestión de Inventario (6 servicios)
	mux.HandleFunc("GET /api/productos", s.handleListarProductos)
	mux.HandleFunc("GET /api/productos/{codigo}", s.handleObtenerProducto)
	mux.HandleFunc("POST /api/productos", s.handleCrearProducto)
	mux.HandleFunc("PUT /api/productos/{codigo}/precio", s.handleActualizarPrecio)
	mux.HandleFunc("POST /api/productos/{codigo}/reponer", s.handleReponerStock)
	mux.HandleFunc("DELETE /api/productos/{codigo}", s.handleEliminarProducto)

	// Ventas, Facturación y Reportes (4 servicios)
	mux.HandleFunc("POST /api/ventas", s.handleRegistrarVenta)
	mux.HandleFunc("GET /api/facturas", s.handleListarFacturas)
	mux.HandleFunc("GET /api/reportes/ventas", s.handleReporteVentas)
	mux.HandleFunc("GET /api/reportes/inventario", s.handleReporteInventario)

	return mux
}

// --- DTOs (Data Transfer Objects) para serialización JSON ---

type productoDTO struct {
	Tipo     string  `json:"tipo"`
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Atributo string  `json:"atributo"` // Talla para Prenda, Material para Accesorio
	Precio   float64 `json:"precio"`
	Stock    int     `json:"stock"`
	Detalle  string  `json:"detalle"`
}

type crearProductoRequest struct {
	Tipo     string  `json:"tipo"` // "prenda" o "accesorio"
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Atributo string  `json:"atributo"` // talla o material
	Precio   float64 `json:"precio"`
	Stock    int     `json:"stock"`
}

type actualizarPrecioRequest struct {
	Precio float64 `json:"precio"`
}

type reponerStockRequest struct {
	Cantidad int `json:"cantidad"`
}

type itemVentaRequest struct {
	Codigo    string  `json:"codigo"`
	Cantidad  int     `json:"cantidad"`
	Descuento float64 `json:"descuento"`
}

type crearVentaRequest struct {
	Cliente string             `json:"cliente"`
	Items   []itemVentaRequest `json:"items"`
}

type itemVentaDTO struct {
	Codigo         string  `json:"codigo"`
	Nombre         string  `json:"nombre"`
	Cantidad       int     `json:"cantidad"`
	PrecioUnitario float64 `json:"precio_unitario"`
	Descuento      float64 `json:"descuento"`
	Subtotal       float64 `json:"subtotal"`
}

type facturaDTO struct {
	Numero   string         `json:"numero"`
	Cliente  string         `json:"cliente"`
	Items    []itemVentaDTO `json:"items,omitempty"`
	Subtotal float64        `json:"subtotal"`
	IVA      float64        `json:"iva"`
	Total    float64        `json:"total"`
}

type reporteVentasDTO struct {
	FacturasEmitidas int     `json:"facturas_emitidas"`
	RecaudacionTotal float64 `json:"recaudacion_total"`
}

type alertaProductoDTO struct {
	Codigo string `json:"codigo"`
	Nombre string `json:"nombre"`
	Stock  int    `json:"stock"`
	Estado string `json:"estado"`
}

type reporteInventarioDTO struct {
	StockMinimo int                 `json:"stock_minimo"`
	Productos   []alertaProductoDTO `json:"productos"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type mensajeResponse struct {
	Mensaje string `json:"mensaje"`
}

// --- Helpers de serialización y mapeo ---

func escribirJSON(w http.ResponseWriter, status int, datos any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(datos)
}

func aProductoDTO(v inventario.Vendible) productoDTO {
	dto := productoDTO{
		Codigo:  v.Codigo(),
		Nombre:  v.Nombre(),
		Precio:  v.Precio(),
		Stock:   v.Stock(),
		Detalle: v.Detalle(),
	}
	switch prod := v.(type) {
	case *inventario.Prenda:
		dto.Tipo = "prenda"
		dto.Atributo = prod.Talla()
	case *inventario.Accesorio:
		dto.Tipo = "accesorio"
		dto.Atributo = prod.Material()
	}
	return dto
}

// --- Handlers HTTP ---

// 1. GET /api/productos
func (s *TiendaServer) handleListarProductos(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	productos := s.inv.ListarProductos()
	respuesta := make([]productoDTO, 0, len(productos))
	for _, p := range productos {
		respuesta = append(respuesta, aProductoDTO(p))
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// 2. GET /api/productos/{codigo}
func (s *TiendaServer) handleObtenerProducto(w http.ResponseWriter, r *http.Request) {
	codigo := r.PathValue("codigo")

	s.mu.RLock()
	defer s.mu.RUnlock()

	prod, err := s.inv.BuscarPorCodigo(codigo)
	if err != nil {
		escribirJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
		return
	}
	escribirJSON(w, http.StatusOK, aProductoDTO(prod))
}

// 3. POST /api/productos
func (s *TiendaServer) handleCrearProducto(w http.ResponseWriter, r *http.Request) {
	var req crearProductoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, errorResponse{Error: "JSON de entrada inválido"})
		return
	}

	var nuevo inventario.Vendible
	var err error
	switch strings.ToLower(strings.TrimSpace(req.Tipo)) {
	case "prenda":
		nuevo, err = inventario.NewPrenda(req.Codigo, req.Nombre, req.Atributo, req.Precio, req.Stock)
	case "accesorio":
		nuevo, err = inventario.NewAccesorio(req.Codigo, req.Nombre, req.Atributo, req.Precio, req.Stock)
	default:
		escribirJSON(w, http.StatusBadRequest, errorResponse{Error: "el campo 'tipo' debe ser 'prenda' o 'accesorio'"})
		return
	}

	if err != nil {
		escribirJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.inv.RegistrarProducto(nuevo); err != nil {
		escribirJSON(w, http.StatusConflict, errorResponse{Error: err.Error()})
		return
	}
	escribirJSON(w, http.StatusCreated, aProductoDTO(nuevo))
}

// 4. PUT /api/productos/{codigo}/precio
func (s *TiendaServer) handleActualizarPrecio(w http.ResponseWriter, r *http.Request) {
	codigo := r.PathValue("codigo")
	var req actualizarPrecioRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, errorResponse{Error: "JSON de entrada inválido"})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	prod, err := s.inv.BuscarPorCodigo(codigo)
	if err != nil {
		escribirJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
		return
	}
	if err := prod.SetPrecio(req.Precio); err != nil {
		escribirJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}
	escribirJSON(w, http.StatusOK, aProductoDTO(prod))
}

// 5. POST /api/productos/{codigo}/reponer
func (s *TiendaServer) handleReponerStock(w http.ResponseWriter, r *http.Request) {
	codigo := r.PathValue("codigo")
	var req reponerStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, errorResponse{Error: "JSON de entrada inválido"})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	prod, err := s.inv.BuscarPorCodigo(codigo)
	if err != nil {
		escribirJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
		return
	}
	if err := prod.ReponerStock(req.Cantidad); err != nil {
		escribirJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}
	escribirJSON(w, http.StatusOK, aProductoDTO(prod))
}

// 6. DELETE /api/productos/{codigo}
func (s *TiendaServer) handleEliminarProducto(w http.ResponseWriter, r *http.Request) {
	codigo := r.PathValue("codigo")

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.inv.EliminarProducto(codigo); err != nil {
		escribirJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
		return
	}
	escribirJSON(w, http.StatusOK, mensajeResponse{
		Mensaje: fmt.Sprintf("producto %s eliminado correctamente", strings.ToUpper(strings.TrimSpace(codigo))),
	})
}

// 7. POST /api/ventas (Orquesta venta, descuento de stock, facturación con IVA 15% y reporte)
func (s *TiendaServer) handleRegistrarVenta(w http.ResponseWriter, r *http.Request) {
	var req crearVentaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		escribirJSON(w, http.StatusBadRequest, errorResponse{Error: "JSON de entrada inválido"})
		return
	}
	if len(req.Items) == 0 {
		escribirJSON(w, http.StatusBadRequest, errorResponse{Error: "la venta debe incluir al menos un artículo"})
		return
	}

	// Bloqueo exclusivo: garantiza que dos clientes concurrentes no compren el último stock a la vez.
	s.mu.Lock()
	defer s.mu.Unlock()

	siguienteNum := s.contadorVta + 1
	orden, err := venta.NewVenta(fmt.Sprintf("V-%03d", siguienteNum), req.Cliente)
	if err != nil {
		escribirJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	for _, itReq := range req.Items {
		prod, err := s.inv.BuscarPorCodigo(itReq.Codigo)
		if err != nil {
			escribirJSON(w, http.StatusNotFound, errorResponse{Error: err.Error()})
			return
		}
		item, err := venta.NewItemVenta(prod, itReq.Cantidad, itReq.Descuento)
		if err != nil {
			escribirJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		if err := orden.AgregarItem(*item); err != nil {
			escribirJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
	}

	if err := orden.Confirmar(); err != nil {
		escribirJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	s.contadorVta = siguienteNum
	fac, err := facturacion.NewFactura(fmt.Sprintf("FAC-%03d", s.contadorVta), orden)
	if err != nil {
		escribirJSON(w, http.StatusInternalServerError, errorResponse{Error: err.Error()})
		return
	}
	if err := s.rep.RegistrarFactura(fac); err != nil {
		escribirJSON(w, http.StatusInternalServerError, errorResponse{Error: err.Error()})
		return
	}

	itemsDTO := make([]itemVentaDTO, 0, len(orden.Items()))
	for _, it := range orden.Items() {
		itemsDTO = append(itemsDTO, itemVentaDTO{
			Codigo:         it.Producto().Codigo(),
			Nombre:         it.Producto().Nombre(),
			Cantidad:       it.Cantidad(),
			PrecioUnitario: it.Producto().Precio(),
			Descuento:      it.Descuento(),
			Subtotal:       it.Subtotal(),
		})
	}

	escribirJSON(w, http.StatusCreated, facturaDTO{
		Numero:   fac.Numero(),
		Cliente:  fac.Cliente(),
		Items:    itemsDTO,
		Subtotal: fac.Subtotal(),
		IVA:      fac.IVA(),
		Total:    fac.Total(),
	})
}

// 8. GET /api/facturas
func (s *TiendaServer) handleListarFacturas(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	facturas := s.rep.Facturas()
	respuesta := make([]facturaDTO, 0, len(facturas))
	for _, f := range facturas {
		respuesta = append(respuesta, facturaDTO{
			Numero:   f.Numero(),
			Cliente:  f.Cliente(),
			Subtotal: f.Subtotal(),
			IVA:      f.IVA(),
			Total:    f.Total(),
		})
	}
	escribirJSON(w, http.StatusOK, respuesta)
}

// 9. GET /api/reportes/ventas
func (s *TiendaServer) handleReporteVentas(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	escribirJSON(w, http.StatusOK, reporteVentasDTO{
		FacturasEmitidas: len(s.rep.Facturas()),
		RecaudacionTotal: s.rep.TotalRecaudado(),
	})
}

// 10. GET /api/reportes/inventario
func (s *TiendaServer) handleReporteInventario(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	umbral := s.rep.StockMinimo()
	productos := s.inv.ListarProductos()
	alertas := make([]alertaProductoDTO, 0, len(productos))

	for _, p := range productos {
		estado := "OK"
		if p.Stock() == 0 {
			estado = "AGOTADO"
		} else if p.Stock() <= umbral {
			estado = "STOCK BAJO (REORDENAR)"
		}
		alertas = append(alertas, alertaProductoDTO{
			Codigo: p.Codigo(),
			Nombre: p.Nombre(),
			Stock:  p.Stock(),
			Estado: estado,
		})
	}

	escribirJSON(w, http.StatusOK, reporteInventarioDTO{
		StockMinimo: umbral,
		Productos:   alertas,
	})
}
