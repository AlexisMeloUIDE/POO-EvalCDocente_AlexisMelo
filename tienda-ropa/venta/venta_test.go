package venta_test

import (
	"math"
	"strings"
	"testing"

	"tienda-ropa/facturacion"
	"tienda-ropa/inventario"
	"tienda-ropa/reportes"
	"tienda-ropa/venta"
)

func casiIguales(a, b float64) bool {
	return math.Abs(a-b) < 0.001
}

func TestFlujoVentaFacturacionYReportes(t *testing.T) {
	prenda, err := inventario.NewPrenda("PRD-01", "Camisa", "M", 40.00, 5)
	if err != nil {
		t.Fatalf("error creando prenda: %v", err)
	}

	orden, err := venta.NewVenta("V-001", "Carlos Pérez")
	if err != nil {
		t.Fatalf("error creando venta: %v", err)
	}

	if _, err := facturacion.NewFactura("FAC-001", orden); err == nil {
		t.Error("se esperaba error al facturar una venta no confirmada")
	}

	item1, err := venta.NewItemVenta(prenda, 2, 10)
	if err != nil {
		t.Fatalf("error creando item: %v", err)
	}
	if err := orden.AgregarItem(*item1); err != nil {
		t.Fatalf("error agregando item: %v", err)
	}

	itemExceso, err := venta.NewItemVenta(prenda, 4, 0)
	if err != nil {
		t.Fatalf("error creando itemExceso: %v", err)
	}
	if err := orden.AgregarItem(*itemExceso); err == nil {
		t.Error("se esperaba error por superar el stock acumulado disponible")
	}

	if err := orden.Confirmar(); err != nil {
		t.Fatalf("error confirmando venta: %v", err)
	}
	if prenda.Stock() != 3 {
		t.Errorf("stock esperado 3 tras venta, obtenido %d", prenda.Stock())
	}

	fac, err := facturacion.NewFactura("FAC-001", orden)
	if err != nil {
		t.Fatalf("error emitiendo factura: %v", err)
	}
	if !casiIguales(fac.Subtotal(), 72.00) || !casiIguales(fac.IVA(), 10.80) || !casiIguales(fac.Total(), 82.80) {
		t.Errorf("cálculo de factura incorrecto: sub=%.2f, iva=%.2f, total=%.2f",
			fac.Subtotal(), fac.IVA(), fac.Total())
	}

	inv := inventario.NewInventario()
	if err := inv.RegistrarProducto(prenda); err != nil {
		t.Fatalf("error registrando prenda en inventario: %v", err)
	}

	rep, err := reportes.NewReporteGeneral(3)
	if err != nil {
		t.Fatalf("error creando reporte general: %v", err)
	}
	if err := rep.RegistrarFactura(fac); err != nil {
		t.Fatalf("error registrando factura en reporte: %v", err)
	}
	if !casiIguales(rep.TotalRecaudado(), 82.80) {
		t.Errorf("recaudación esperada 82.80, obtenida %.2f", rep.TotalRecaudado())
	}

	alerta := rep.AlertaInventario(inv)
	if !strings.Contains(alerta, "STOCK BAJO") {
		t.Errorf("se esperaba alerta de STOCK BAJO para 3 unidades, obtenido: %s", alerta)
	}
}
