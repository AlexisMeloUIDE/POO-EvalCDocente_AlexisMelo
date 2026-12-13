// Package venta gestiona las órdenes de compra, los ítems seleccionados y el descuento de stock.
package venta

import (
	"errors"
	"fmt"
	"strings"

	"tienda-ropa/inventario"
)

// ItemVenta representa una línea de detalle dentro de una orden de venta.
type ItemVenta struct {
	producto  inventario.Vendible
	cantidad  int
	descuento float64
}

// NewItemVenta crea y valida una línea de venta verificando producto, cantidad, descuento y stock.
func NewItemVenta(producto inventario.Vendible, cantidad int, descuento float64) (*ItemVenta, error) {
	if producto == nil {
		return nil, errors.New("el producto del ítem no puede ser nulo")
	}
	if cantidad <= 0 {
		return nil, errors.New("la cantidad debe ser mayor a 0")
	}
	if descuento < 0 || descuento > 100 {
		return nil, errors.New("el descuento debe estar entre 0 y 100")
	}
	if cantidad > producto.Stock() {
		return nil, fmt.Errorf("stock insuficiente para %s (disponible: %d, solicitado: %d)",
			producto.Nombre(), producto.Stock(), cantidad)
	}
	return &ItemVenta{
		producto:  producto,
		cantidad:  cantidad,
		descuento: descuento,
	}, nil
}

// Producto retorna el artículo Vendible asociado a la línea de venta.
func (i ItemVenta) Producto() inventario.Vendible { return i.producto }

// Cantidad retorna el número de unidades solicitadas en la línea de venta.
func (i ItemVenta) Cantidad() int { return i.cantidad }

// Descuento retorna el porcentaje de descuento aplicado (0 a 100).
func (i ItemVenta) Descuento() float64 { return i.descuento }

// Subtotal calcula el importe neto de la línea aplicando el porcentaje de descuento.
func (i ItemVenta) Subtotal() float64 {
	bruto := float64(i.cantidad) * i.producto.Precio()
	return bruto * (1 - i.descuento/100.0)
}

// Venta agrupa una colección cronológica de ítems para un cliente hasta su confirmación.
type Venta struct {
	numero     string
	cliente    string
	items      []ItemVenta
	confirmada bool
}

// NewVenta inicializa una orden de venta abierta validando su número y el nombre del cliente.
func NewVenta(numero, cliente string) (*Venta, error) {
	if strings.TrimSpace(numero) == "" || strings.TrimSpace(cliente) == "" {
		return nil, errors.New("el número de venta y el nombre del cliente son obligatorios")
	}
	return &Venta{
		numero:  strings.TrimSpace(numero),
		cliente: strings.TrimSpace(cliente),
		items:   make([]ItemVenta, 0),
	}, nil
}

// Numero retorna el identificador único de la orden de venta.
func (v Venta) Numero() string { return v.numero }

// Cliente retorna el nombre del comprador asociado a la venta.
func (v Venta) Cliente() string { return v.cliente }

// Confirmada indica si la orden ya fue cerrada y descontada del inventario.
func (v Venta) Confirmada() bool { return v.confirmada }

// Items retorna una copia defensiva del slice de ítems agregados a la venta.
func (v Venta) Items() []ItemVenta {
	return append([]ItemVenta(nil), v.items...)
}

// AgregarItem incorpora una línea de venta verificando el stock acumulado por código SKU.
func (v *Venta) AgregarItem(item ItemVenta) error {
	if v.confirmada {
		return errors.New("no se pueden agregar ítems a una venta ya confirmada")
	}
	if item.producto == nil || item.cantidad <= 0 {
		return errors.New("ítem de venta inválido")
	}

	acumulado := item.cantidad
	for _, existente := range v.items {
		if existente.producto.Codigo() == item.producto.Codigo() {
			acumulado += existente.cantidad
		}
	}
	if acumulado > item.producto.Stock() {
		return fmt.Errorf("stock acumulado insuficiente para %s (disponible: %d, acumulado: %d)",
			item.producto.Nombre(), item.producto.Stock(), acumulado)
	}

	v.items = append(v.items, item)
	return nil
}

// Subtotal calcula la suma de los subtotales netos de todos los ítems de la venta.
func (v Venta) Subtotal() float64 {
	var total float64
	for _, it := range v.items {
		total += it.Subtotal()
	}
	return total
}

// Confirmar valida existencias, descuenta el stock en inventario y marca la venta como confirmada.
func (v *Venta) Confirmar() error {
	if v.confirmada {
		return errors.New("la venta ya fue confirmada anteriormente")
	}
	if len(v.items) == 0 {
		return errors.New("no se puede confirmar una venta sin ítems")
	}

	// Verificación previa de disponibilidad total por SKU para garantizar atomicidad
	requerido := make(map[string]int)
	for _, it := range v.items {
		requerido[it.producto.Codigo()] += it.cantidad
		if requerido[it.producto.Codigo()] > it.producto.Stock() {
			return fmt.Errorf("stock insuficiente al confirmar para %s", it.producto.Nombre())
		}
	}

	for _, it := range v.items {
		if err := it.producto.DescontarStock(it.cantidad); err != nil {
			return err
		}
	}

	v.confirmada = true
	return nil
}
