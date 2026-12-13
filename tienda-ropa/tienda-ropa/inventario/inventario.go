// Package inventario gestiona el catálogo de productos mediante polimorfismo (Vendible)
// y un map indexado por código SKU para búsquedas rápidas.
package inventario

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Vendible define el contrato común para cualquier artículo comercializable en la tienda.
type Vendible interface {
	Codigo() string
	Nombre() string
	Precio() float64
	Stock() int
	SetPrecio(nuevoPrecio float64) error
	DescontarStock(cantidad int) error
	ReponerStock(cantidad int) error
	Detalle() string
}

// Prenda representa una pieza de ropa con talla y control de existencias.
type Prenda struct {
	codigo string
	nombre string
	talla  string
	precio float64
	stock  int
}

// NewPrenda crea y valida una nueva instancia de Prenda.
func NewPrenda(codigo, nombre, talla string, precio float64, stock int) (*Prenda, error) {
	if strings.TrimSpace(codigo) == "" || strings.TrimSpace(nombre) == "" || strings.TrimSpace(talla) == "" {
		return nil, errors.New("código, nombre y talla son obligatorios")
	}
	if precio <= 0 || stock < 0 {
		return nil, errors.New("el precio debe ser mayor a 0 y el stock no puede ser negativo")
	}
	return &Prenda{
		codigo: strings.ToUpper(strings.TrimSpace(codigo)),
		nombre: strings.TrimSpace(nombre),
		talla:  strings.ToUpper(strings.TrimSpace(talla)),
		precio: precio,
		stock:  stock,
	}, nil
}

// Codigo retorna el código SKU único de la prenda.
func (p Prenda) Codigo() string { return p.codigo }

// Nombre retorna el nombre descriptivo de la prenda.
func (p Prenda) Nombre() string { return p.nombre }

// Talla retorna la talla de la prenda (ej. S, M, L, XL).
func (p Prenda) Talla() string { return p.talla }

// Precio retorna el precio unitario vigente de la prenda.
func (p Prenda) Precio() float64 { return p.precio }

// Stock retorna la cantidad de unidades disponibles de la prenda.
func (p Prenda) Stock() int { return p.stock }

// SetPrecio actualiza el precio de la prenda validando que sea mayor a cero.
func (p *Prenda) SetPrecio(nuevoPrecio float64) error {
	if nuevoPrecio <= 0 {
		return fmt.Errorf("precio inválido (%.2f): debe ser mayor a 0", nuevoPrecio)
	}
	p.precio = nuevoPrecio
	return nil
}

// DescontarStock resta unidades vendidas verificando que exista stock suficiente.
func (p *Prenda) DescontarStock(cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad a descontar debe ser mayor a 0")
	}
	if cantidad > p.stock {
		return fmt.Errorf("stock insuficiente para %s (disponible: %d, solicitado: %d)", p.nombre, p.stock, cantidad)
	}
	p.stock -= cantidad
	return nil
}

// ReponerStock suma nuevas unidades de la prenda al inventario.
func (p *Prenda) ReponerStock(cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad a reponer debe ser mayor a 0")
	}
	p.stock += cantidad
	return nil
}

// Detalle devuelve la descripción formateada de la prenda.
func (p Prenda) Detalle() string {
	return fmt.Sprintf("[Prenda] %s - %s (Talla %s) | $%.2f | Stock: %d",
		p.codigo, p.nombre, p.talla, p.precio, p.stock)
}

// Accesorio representa un complemento (gorras, cinturones, bufandas) e implementa Vendible.
type Accesorio struct {
	codigo   string
	nombre   string
	material string
	precio   float64
	stock    int
}

// NewAccesorio crea y valida una nueva instancia de Accesorio.
func NewAccesorio(codigo, nombre, material string, precio float64, stock int) (*Accesorio, error) {
	if strings.TrimSpace(codigo) == "" || strings.TrimSpace(nombre) == "" || strings.TrimSpace(material) == "" {
		return nil, errors.New("código, nombre y material son obligatorios")
	}
	if precio <= 0 || stock < 0 {
		return nil, errors.New("el precio debe ser mayor a 0 y el stock no puede ser negativo")
	}
	return &Accesorio{
		codigo:   strings.ToUpper(strings.TrimSpace(codigo)),
		nombre:   strings.TrimSpace(nombre),
		material: strings.TrimSpace(material),
		precio:   precio,
		stock:    stock,
	}, nil
}

// Codigo retorna el código SKU único del accesorio.
func (a Accesorio) Codigo() string { return a.codigo }

// Nombre retorna el nombre descriptivo del accesorio.
func (a Accesorio) Nombre() string { return a.nombre }

// Material retorna el material de fabricación del accesorio.
func (a Accesorio) Material() string { return a.material }

// Precio retorna el precio unitario vigente del accesorio.
func (a Accesorio) Precio() float64 { return a.precio }

// Stock retorna la cantidad de unidades disponibles del accesorio.
func (a Accesorio) Stock() int { return a.stock }

// SetPrecio modifica el precio del accesorio validando que sea mayor a cero.
func (a *Accesorio) SetPrecio(nuevoPrecio float64) error {
	if nuevoPrecio <= 0 {
		return fmt.Errorf("precio inválido (%.2f): debe ser mayor a 0", nuevoPrecio)
	}
	a.precio = nuevoPrecio
	return nil
}

// DescontarStock resta unidades vendidas del accesorio verificando disponibilidad.
func (a *Accesorio) DescontarStock(cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad a descontar debe ser mayor a 0")
	}
	if cantidad > a.stock {
		return fmt.Errorf("stock insuficiente para %s (disponible: %d, solicitado: %d)", a.nombre, a.stock, cantidad)
	}
	a.stock -= cantidad
	return nil
}

// ReponerStock añade nuevas unidades del accesorio al inventario.
func (a *Accesorio) ReponerStock(cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad a reponer debe ser mayor a 0")
	}
	a.stock += cantidad
	return nil
}

// Detalle devuelve la descripción formateada del accesorio.
func (a Accesorio) Detalle() string {
	return fmt.Sprintf("[Accesorio] %s - %s (%s) | $%.2f | Stock: %d",
		a.codigo, a.nombre, a.material, a.precio, a.stock)
}

// Inventario almacena artículos Vendible en un map para búsqueda directa por código SKU.
type Inventario struct {
	productos map[string]Vendible
}

// NewInventario inicializa un contenedor de inventario vacío.
func NewInventario() *Inventario {
	return &Inventario{productos: make(map[string]Vendible)}
}

// RegistrarProducto agrega un artículo Vendible válido rechazando valores nulos o códigos repetidos.
func (inv *Inventario) RegistrarProducto(p Vendible) error {
	if p == nil {
		return errors.New("el producto no puede ser nulo")
	}
	switch v := p.(type) {
	case *Prenda:
		if v == nil {
			return errors.New("la prenda no puede ser nula")
		}
	case *Accesorio:
		if v == nil {
			return errors.New("el accesorio no puede ser nulo")
		}
	}

	if _, existe := inv.productos[p.Codigo()]; existe {
		return fmt.Errorf("el código %s ya está registrado", p.Codigo())
	}
	inv.productos[p.Codigo()] = p
	return nil
}

// BuscarPorCodigo recupera un producto registrado mediante su clave SKU.
func (inv *Inventario) BuscarPorCodigo(codigo string) (Vendible, error) {
	prod, existe := inv.productos[strings.ToUpper(strings.TrimSpace(codigo))]
	if !existe {
		return nil, fmt.Errorf("producto %q no encontrado", codigo)
	}
	return prod, nil
}

// EliminarProducto retira un artículo del catálogo según su código SKU.
func (inv *Inventario) EliminarProducto(codigo string) error {
	clave := strings.ToUpper(strings.TrimSpace(codigo))
	if _, existe := inv.productos[clave]; !existe {
		return fmt.Errorf("producto %q no encontrado", codigo)
	}
	delete(inv.productos, clave)
	return nil
}

// ListarProductos retorna un slice ordenado por código con todos los productos registrados.
func (inv *Inventario) ListarProductos() []Vendible {
	claves := make([]string, 0, len(inv.productos))
	for k := range inv.productos {
		claves = append(claves, k)
	}
	sort.Strings(claves)

	lista := make([]Vendible, 0, len(claves))
	for _, k := range claves {
		lista = append(lista, inv.productos[k])
	}
	return lista
}
