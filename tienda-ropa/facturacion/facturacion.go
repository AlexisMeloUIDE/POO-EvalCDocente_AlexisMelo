// Package facturacion emite comprobantes inmutables con cálculo de IVA a partir de ventas confirmadas.
package facturacion

import (
	"errors"
	"fmt"
	"strings"

	"tienda-ropa/venta"
)

// TasaIVA define el porcentaje del Impuesto al Valor Agregado aplicado en Ecuador (15%).
const TasaIVA = 0.15

// Factura representa un comprobante de venta emitido con sus valores tributarios congelados.
type Factura struct {
	numero   string
	cliente  string
	items    []venta.ItemVenta
	subtotal float64
	iva      float64
	total    float64
}

// NewFactura construye una factura inmutable a partir de una orden de venta previamente confirmada.
func NewFactura(numero string, v *venta.Venta) (*Factura, error) {
	if strings.TrimSpace(numero) == "" {
		return nil, errors.New("el número de factura es obligatorio")
	}
	if v == nil {
		return nil, errors.New("la venta no puede ser nula")
	}
	if !v.Confirmada() {
		return nil, errors.New("solo se puede facturar una venta confirmada")
	}

	sub := v.Subtotal()
	impuesto := sub * TasaIVA

	return &Factura{
		numero:   strings.TrimSpace(numero),
		cliente:  v.Cliente(),
		items:    v.Items(),
		subtotal: sub,
		iva:      impuesto,
		total:    sub + impuesto,
	}, nil
}

// Numero retorna el código secuencial de la factura.
func (f Factura) Numero() string { return f.numero }

// Cliente retorna el nombre del cliente registrado en la factura.
func (f Factura) Cliente() string { return f.cliente }

// Items retorna una copia de las líneas de detalle facturadas.
func (f Factura) Items() []venta.ItemVenta {
	return append([]venta.ItemVenta(nil), f.items...)
}

// Subtotal retorna la base imponible neta antes de impuestos.
func (f Factura) Subtotal() float64 { return f.subtotal }

// IVA retorna el monto correspondiente al 15% de impuesto calculado.
func (f Factura) IVA() float64 { return f.iva }

// Total retorna el valor final a pagar incluido el IVA.
func (f Factura) Total() float64 { return f.total }

// GenerarDetalle construye una representación textual formateada del comprobante.
func (f Factura) GenerarDetalle() string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "=== FACTURA %s ===\n", f.numero)
	fmt.Fprintf(&sb, "Cliente: %s\n", f.cliente)
	for _, it := range f.items {
		fmt.Fprintf(&sb, "  - %s x%d (Desc: %.0f%%): $%.2f\n",
			it.Producto().Nombre(), it.Cantidad(), it.Descuento(), it.Subtotal())
	}
	fmt.Fprintf(&sb, "Subtotal: $%.2f | IVA (15%%): $%.2f | Total: $%.2f",
		f.subtotal, f.iva, f.total)
	return sb.String()
}
