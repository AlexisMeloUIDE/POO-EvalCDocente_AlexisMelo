// Package reportes consolida las facturas emitidas y genera alertas de stock bajo.
package reportes

import (
	"errors"
	"fmt"
	"strings"

	"tienda-ropa/facturacion"
	"tienda-ropa/inventario"
)

// ReporteGeneral almacena el historial de facturas y controla el umbral mínimo de existencias.
type ReporteGeneral struct {
	stockMinimo int
	facturas    []*facturacion.Factura
}

// NewReporteGeneral crea un gestor de reportes validando que el umbral de stock mínimo no sea negativo.
func NewReporteGeneral(stockMinimo int) (*ReporteGeneral, error) {
	if stockMinimo < 0 {
		return nil, errors.New("el stock mínimo no puede ser negativo")
	}
	return &ReporteGeneral{
		stockMinimo: stockMinimo,
		facturas:    make([]*facturacion.Factura, 0),
	}, nil
}

// StockMinimo retorna el umbral configurado para generar alertas de reposición.
func (r ReporteGeneral) StockMinimo() int {
	return r.stockMinimo
}

// Facturas retorna una copia del slice cronológico de facturas registradas.
func (r ReporteGeneral) Facturas() []*facturacion.Factura {
	return append([]*facturacion.Factura(nil), r.facturas...)
}

// TotalRecaudado suma los montos totales (con IVA) de todas las facturas emitidas.
func (r ReporteGeneral) TotalRecaudado() float64 {
	var total float64
	for _, f := range r.facturas {
		total += f.Total()
	}
	return total
}

// RegistrarFactura agrega una factura válida al historial acumulado del día.
func (r *ReporteGeneral) RegistrarFactura(f *facturacion.Factura) error {
	if f == nil {
		return errors.New("no se puede registrar una factura nula")
	}
	r.facturas = append(r.facturas, f)
	return nil
}

// ResumenVentas devuelve el total de comprobantes e ingresos acumulados en formato textual.
func (r ReporteGeneral) ResumenVentas() string {
	return fmt.Sprintf("=== REPORTE DE VENTAS ===\nFacturas emitidas: %d | Recaudación total (con IVA): $%.2f",
		len(r.facturas), r.TotalRecaudado())
}

// AlertaInventario audita polimórficamente cada producto del inventario frente al umbral mínimo.
func (r ReporteGeneral) AlertaInventario(inv *inventario.Inventario) string {
	if inv == nil {
		return "=== ESTADO DE INVENTARIO ===\nInventario no disponible."
	}

	var sb strings.Builder
	sb.WriteString("=== ESTADO DE INVENTARIO ===\n")
	for _, p := range inv.ListarProductos() {
		estado := "OK"
		if p.Stock() == 0 {
			estado = "AGOTADO"
		} else if p.Stock() <= r.stockMinimo {
			estado = "STOCK BAJO (REORDENAR)"
		}
		fmt.Fprintf(&sb, "  %s - %s: %d uds -> %s\n", p.Codigo(), p.Nombre(), p.Stock(), estado)
	}
	return strings.TrimSpace(sb.String())
}
