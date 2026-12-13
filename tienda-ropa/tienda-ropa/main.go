package main

import (
	"fmt"
	"log"
	"net/http"

	"tienda-ropa/api"
	"tienda-ropa/inventario"
	"tienda-ropa/reportes"
)

func main() {
	inv := inventario.NewInventario()
	rep, err := reportes.NewReporteGeneral(3)
	if err != nil {
		log.Fatal(err)
	}

	// Precargar catálogo inicial (Prenda y Accesorio implementan Vendible)
	p1, err := inventario.NewPrenda("PRD-01", "Camiseta Oversize", "M", 22.00, 10)
	if err != nil {
		log.Fatal(err)
	}
	p2, err := inventario.NewPrenda("PRD-02", "Jean Cargo", "32", 45.00, 4)
	if err != nil {
		log.Fatal(err)
	}
	a1, err := inventario.NewAccesorio("ACC-01", "Gorra Urbana", "Algodón", 15.00, 6)
	if err != nil {
		log.Fatal(err)
	}

	for _, prod := range []inventario.Vendible{p1, p2, a1} {
		if err := inv.RegistrarProducto(prod); err != nil {
			log.Fatal(err)
		}
	}

	servidor := api.NewTiendaServer(inv, rep)
	puerto := ":8080"

	fmt.Println("=== SERVIDOR WEB TIENDA DE ROPA (API REST JSON) ===")
	fmt.Printf("Escuchando en http://localhost%s\n", puerto)
	fmt.Println("Endpoints disponibles:")
	fmt.Println("  GET    /api/productos")
	fmt.Println("  GET    /api/productos/{codigo}")
	fmt.Println("  POST   /api/productos")
	fmt.Println("  PUT    /api/productos/{codigo}/precio")
	fmt.Println("  POST   /api/productos/{codigo}/reponer")
	fmt.Println("  DELETE /api/productos/{codigo}")
	fmt.Println("  POST   /api/ventas")
	fmt.Println("  GET    /api/facturas")
	fmt.Println("  GET    /api/reportes/ventas")
	fmt.Println("  GET    /api/reportes/inventario")

	if err := http.ListenAndServe(puerto, servidor.Handler()); err != nil {
		log.Fatal(err)
	}
}
