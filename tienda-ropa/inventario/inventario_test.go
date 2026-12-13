package inventario

import "testing"

func TestConstructoresYValidaciones(t *testing.T) {
	prenda, err := NewPrenda("prd-10", "Sudadera", "L", 35.00, 8)
	if err != nil {
		t.Fatalf("no se esperaba error al crear prenda válida: %v", err)
	}
	if prenda.Codigo() != "PRD-10" || prenda.Talla() != "L" || prenda.Stock() != 8 {
		t.Errorf("datos inesperados en prenda: %+v", prenda)
	}

	if _, err := NewPrenda("", "Sin Código", "M", 10, 5); err == nil {
		t.Error("se esperaba error por código vacío")
	}
	if _, err := NewAccesorio("ACC-99", "Cinturón", "Cuero", -5.0, 3); err == nil {
		t.Error("se esperaba error por precio negativo")
	}
	if _, err := NewAccesorio("ACC-99", "Cinturón", "Cuero", 15.0, -1); err == nil {
		t.Error("se esperaba error por stock negativo")
	}
}

func TestMutacionesEncapsuladas(t *testing.T) {
	acc, err := NewAccesorio("ACC-05", "Bufanda", "Lana", 18.00, 5)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	if err := acc.SetPrecio(0); err == nil {
		t.Error("SetPrecio debe rechazar precio 0")
	}
	if err := acc.SetPrecio(20.50); err != nil || acc.Precio() != 20.50 {
		t.Errorf("fallo al actualizar precio: err=%v, precio=%.2f", err, acc.Precio())
	}

	if err := acc.DescontarStock(3); err != nil || acc.Stock() != 2 {
		t.Errorf("fallo al descontar stock: err=%v, stock=%d", err, acc.Stock())
	}
	if err := acc.DescontarStock(5); err == nil {
		t.Error("se esperaba error por stock insuficiente")
	}
	if err := acc.ReponerStock(4); err != nil || acc.Stock() != 6 {
		t.Errorf("fallo al reponer stock: err=%v, stock=%d", err, acc.Stock())
	}
}

func TestCatalogoInventario(t *testing.T) {
	inv := NewInventario()

	p1, err := NewPrenda("PRD-01", "Camiseta", "M", 20.0, 10)
	if err != nil {
		t.Fatalf("error creando p1: %v", err)
	}
	a1, err := NewAccesorio("ACC-01", "Gorra", "Dril", 12.0, 5)
	if err != nil {
		t.Fatalf("error creando a1: %v", err)
	}

	if err := inv.RegistrarProducto(p1); err != nil {
		t.Fatalf("error registrando p1: %v", err)
	}
	if err := inv.RegistrarProducto(a1); err != nil {
		t.Fatalf("error registrando a1: %v", err)
	}
	if err := inv.RegistrarProducto(p1); err == nil {
		t.Error("se esperaba error al registrar código SKU duplicado")
	}

	var prendaNula *Prenda
	if err := inv.RegistrarProducto(prendaNula); err == nil {
		t.Error("se esperaba error al intentar registrar un puntero nil")
	}

	encontrado, err := inv.BuscarPorCodigo("prd-01")
	if err != nil || encontrado.Nombre() != "Camiseta" {
		t.Errorf("fallo en BuscarPorCodigo: %v", err)
	}

	if len(inv.ListarProductos()) != 2 {
		t.Errorf("se esperaban 2 productos, se obtuvieron %d", len(inv.ListarProductos()))
	}

	if err := inv.EliminarProducto("ACC-01"); err != nil {
		t.Errorf("error eliminando producto existente: %v", err)
	}
	if _, err := inv.BuscarPorCodigo("ACC-01"); err == nil {
		t.Error("el producto eliminado no debería encontrarse")
	}
}
