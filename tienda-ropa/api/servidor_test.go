package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"tienda-ropa/api"
	"tienda-ropa/inventario"
	"tienda-ropa/reportes"
)

func configurarServidorPrueba(t *testing.T) http.Handler {
	t.Helper()
	inv := inventario.NewInventario()
	rep, err := reportes.NewReporteGeneral(3)
	if err != nil {
		t.Fatal(err)
	}

	p1, err := inventario.NewPrenda("PRD-01", "Camiseta Básica", "M", 20.00, 10)
	if err != nil {
		t.Fatal(err)
	}
	a1, err := inventario.NewAccesorio("ACC-01", "Gorra", "Algodón", 15.00, 5)
	if err != nil {
		t.Fatal(err)
	}
	if err := inv.RegistrarProducto(p1); err != nil {
		t.Fatal(err)
	}
	if err := inv.RegistrarProducto(a1); err != nil {
		t.Fatal(err)
	}

	srv := api.NewTiendaServer(inv, rep)
	return srv.Handler()
}

func ejecutarPeticion(t *testing.T, h http.Handler, metodo, ruta string, cuerpo any) *httptest.ResponseRecorder {
	t.Helper()
	var bodyReader *bytes.Reader
	if cuerpo != nil {
		datos, err := json.Marshal(cuerpo)
		if err != nil {
			t.Fatalf("error serializando JSON de prueba: %v", err)
		}
		bodyReader = bytes.NewReader(datos)
	} else {
		bodyReader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(metodo, ruta, bodyReader)
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestServiciosWebYEscenarioAceptacion(t *testing.T) {
	handler := configurarServidorPrueba(t)

	res := ejecutarPeticion(t, handler, http.MethodGet, "/api/productos", nil)
	if res.Code != http.StatusOK {
		t.Fatalf("GET /api/productos esperaba 200, obtuvo %d", res.Code)
	}

	nuevoProd := map[string]any{
		"tipo":     "prenda",
		"codigo":   "PRD-02",
		"nombre":   "Chaqueta",
		"atributo": "L",
		"precio":   50.00,
		"stock":    2,
	}
	res = ejecutarPeticion(t, handler, http.MethodPost, "/api/productos", nuevoProd)
	if res.Code != http.StatusCreated {
		t.Fatalf("POST /api/productos esperaba 201, obtuvo %d: %s", res.Code, res.Body.String())
	}

	res = ejecutarPeticion(t, handler, http.MethodGet, "/api/productos/PRD-02", nil)
	if res.Code != http.StatusOK {
		t.Fatalf("GET /api/productos/PRD-02 esperaba 200, obtuvo %d", res.Code)
	}

	res = ejecutarPeticion(t, handler, http.MethodPut, "/api/productos/PRD-02/precio", map[string]any{"precio": 60.00})
	if res.Code != http.StatusOK {
		t.Fatalf("PUT precio esperaba 200, obtuvo %d", res.Code)
	}

	res = ejecutarPeticion(t, handler, http.MethodPost, "/api/productos/PRD-02/reponer", map[string]any{"cantidad": 3})
	if res.Code != http.StatusOK {
		t.Fatalf("POST reponer esperaba 200, obtuvo %d", res.Code)
	}

	ventaReq := map[string]any{
		"cliente": "Ana Torres",
		"items": []map[string]any{
			{"codigo": "PRD-02", "cantidad": 2, "descuento": 0},
		},
	}
	res = ejecutarPeticion(t, handler, http.MethodPost, "/api/ventas", ventaReq)
	if res.Code != http.StatusCreated {
		t.Fatalf("POST /api/ventas esperaba 201, obtuvo %d: %s", res.Code, res.Body.String())
	}

	res = ejecutarPeticion(t, handler, http.MethodGet, "/api/facturas", nil)
	if res.Code != http.StatusOK {
		t.Fatalf("GET /api/facturas esperaba 200, obtuvo %d", res.Code)
	}

	res = ejecutarPeticion(t, handler, http.MethodGet, "/api/reportes/ventas", nil)
	if res.Code != http.StatusOK {
		t.Fatalf("GET /api/reportes/ventas esperaba 200, obtuvo %d", res.Code)
	}
	var repVentas struct {
		FacturasEmitidas int     `json:"facturas_emitidas"`
		RecaudacionTotal float64 `json:"recaudacion_total"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &repVentas); err != nil {
		t.Fatalf("error decodificando reporte de ventas: %v", err)
	}
	if repVentas.FacturasEmitidas != 1 || repVentas.RecaudacionTotal != 138.00 {
		t.Errorf("reporte de ventas inesperado: %+v", repVentas)
	}

	res = ejecutarPeticion(t, handler, http.MethodGet, "/api/reportes/inventario", nil)
	if res.Code != http.StatusOK {
		t.Fatalf("GET /api/reportes/inventario esperaba 200, obtuvo %d", res.Code)
	}

	res = ejecutarPeticion(t, handler, http.MethodDelete, "/api/productos/ACC-01", nil)
	if res.Code != http.StatusOK {
		t.Fatalf("DELETE /api/productos/ACC-01 esperaba 200, obtuvo %d", res.Code)
	}
	res = ejecutarPeticion(t, handler, http.MethodGet, "/api/productos/ACC-01", nil)
	if res.Code != http.StatusNotFound {
		t.Errorf("se esperaba 404 tras eliminar ACC-01, obtuvo %d", res.Code)
	}
}

func TestConcurrenciaVentasSimultaneas(t *testing.T) {
	handler := configurarServidorPrueba(t)

	const totalSolicitudes = 25
	var wg sync.WaitGroup
	var muResultados sync.Mutex
	exitosas := 0
	rechazadas := 0

	wg.Add(totalSolicitudes)
	for i := 0; i < totalSolicitudes; i++ {
		go func() {
			defer wg.Done()
			payload := map[string]any{
				"cliente": "Cliente Concurrente",
				"items": []map[string]any{
					{"codigo": "PRD-01", "cantidad": 1, "descuento": 0},
				},
			}
			res := ejecutarPeticion(t, handler, http.MethodPost, "/api/ventas", payload)

			muResultados.Lock()
			defer muResultados.Unlock()
			switch res.Code {
			case http.StatusCreated:
				exitosas++
			case http.StatusBadRequest:
				rechazadas++
			default:
				t.Errorf("código HTTP inesperado en concurrencia: %d", res.Code)
			}
		}()
	}

	wg.Wait()

	if exitosas != 10 || rechazadas != 15 {
		t.Fatalf("integridad comprometida: exitosas=%d (esperado 10), rechazadas=%d (esperado 15)",
			exitosas, rechazadas)
	}

	resProd := ejecutarPeticion(t, handler, http.MethodGet, "/api/productos/PRD-01", nil)
	var prod struct {
		Stock int `json:"stock"`
	}
	if err := json.Unmarshal(resProd.Body.Bytes(), &prod); err != nil {
		t.Fatalf("error decodificando producto: %v", err)
	}
	if prod.Stock != 0 {
		t.Errorf("stock final esperado 0, obtenido %d", prod.Stock)
	}
}
