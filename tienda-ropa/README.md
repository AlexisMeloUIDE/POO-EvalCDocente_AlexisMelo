# Sistema de Gestión de Tienda de Ropa (`tienda-ropa`) — Servicios Web REST en Go

* **Estudiante:** Alexis Melo
* **Universidad:** Universidad Internacional del Ecuador (UIDE)
* **Asignatura:** Programación Orientada a Objetos (Semestre 3)
* **Evaluación:** Evaluación en Contacto con el Docente — Generación de Servicios Web del Sistema
* **Fecha de entrega:** Domingo, 13 de diciembre de 2026

---

## 1. Objetivo del Proyecto

Exponer el sistema modular de gestión de una tienda de ropa desarrollado en Go (`inventario`, `venta`, `facturacion` y `reportes`) como una **aplicación web REST con intercambio de datos en formato JSON**, aplicando los cuatro pilares de la Programación Orientada a Objetos en Go (encapsulación, composición, manejo explícito de errores e interfaces polimórficas), control de concurrencia mediante `sync.RWMutex` y pruebas automatizadas.

---

## 2. Arquitectura y Diagrama de Clases

El sistema separa la lógica de negocio encapsulada en paquetes de dominio y utiliza una capa de transporte HTTP (`api`) con **DTOs (*Data Transfer Objects*)** etiquetados con `json:"..."` para serializar y deserializar peticiones sin romper la privacidad de los atributos internos.

```mermaid
classDiagram
    class Vendible {
        <<interface>>
        +Codigo() string
        +Nombre() string
        +Precio() float64
        +Stock() int
        +SetPrecio(nuevoPrecio float64) error
        +DescontarStock(cantidad int) error
        +ReponerStock(cantidad int) error
        +Detalle() string
    }

    class Prenda {
        -codigo string
        -nombre string
        -talla string
        -precio float64
        -stock int
        +NewPrenda(...) (*Prenda, error)
        +Talla() string
        +SetPrecio(float64) error
        +DescontarStock(int) error
        +ReponerStock(int) error
    }

    class Accesorio {
        -codigo string
        -nombre string
        -material string
        -precio float64
        -stock int
        +NewAccesorio(...) (*Accesorio, error)
        +Material() string
        +SetPrecio(float64) error
        +DescontarStock(int) error
        +ReponerStock(int) error
    }

    class Inventario {
        -productos map~string, Vendible~
        +NewInventario() *Inventario
        +RegistrarProducto(p Vendible) error
        +BuscarPorCodigo(codigo string) (Vendible, error)
        +EliminarProducto(codigo string) error
        +ListarProductos() []Vendible
    }

    class ItemVenta {
        -producto Vendible
        -cantidad int
        -descuento float64
        +NewItemVenta(...) (*ItemVenta, error)
        +Subtotal() float64
    }

    class Venta {
        -numero string
        -cliente string
        -items []ItemVenta
        -confirmada bool
        +NewVenta(numero, cliente string) (*Venta, error)
        +AgregarItem(item ItemVenta) error
        +Subtotal() float64
        +Confirmar() error
    }

    class Factura {
        -numero string
        -cliente string
        -items []venta.ItemVenta
        -subtotal float64
        -iva float64
        -total float64
        +NewFactura(numero string, v *Venta) (*Factura, error)
        +Total() float64
        +GenerarDetalle() string
    }

    class ReporteGeneral {
        -stockMinimo int
        -facturas []*Factura
        +NewReporteGeneral(stockMinimo int) (*ReporteGeneral, error)
        +RegistrarFactura(f *Factura) error
        +TotalRecaudado() float64
        +AlertaInventario(inv *Inventario) string
    }

    class TiendaServer {
        -mu sync.RWMutex
        -inv *Inventario
        -rep *ReporteGeneral
        -contadorVta int
        +NewTiendaServer(inv, rep) *TiendaServer
        +Handler() http.Handler
    }

    Vendible <|.. Prenda : implementa
    Vendible <|.. Accesorio : implementa
    Inventario o-- Vendible : almacena por SKU
    ItemVenta --> Vendible : referencia
    Venta *-- ItemVenta : compone
    Factura ..> Venta : requiere confirmada
    ReporteGeneral o-- Factura : consolida
    TiendaServer --> Inventario : protege con RWMutex
    TiendaServer --> ReporteGeneral : protege con RWMutex
```

---

## 3. Catálogo de Servicios Web JSON (10 Endpoints)

| # | Método | Ruta | Paquete POO | Descripción |
| :- | :--- | :--- | :--- | :--- |
| **1** | `GET` | `/api/productos` | `inventario` | Lista polimórficamente prendas y accesorios en JSON. |
| **2** | `GET` | `/api/productos/{codigo}` | `inventario` | Consulta un producto específico por código SKU (`200` / `404`). |
| **3** | `POST` | `/api/productos` | `inventario` | Registra una `Prenda` o `Accesorio` validando reglas de negocio (`201` / `400`). |
| **4** | `PUT` | `/api/productos/{codigo}/precio` | `inventario` | Actualiza el precio mediante `SetPrecio()` (`200` / `400`). |
| **5** | `POST` | `/api/productos/{codigo}/reponer` | `inventario` | Incrementa existencias mediante `ReponerStock()` (`200` / `400`). |
| **6** | `DELETE` | `/api/productos/{codigo}` | `inventario` | Elimina un producto del catálogo (`200` / `404`). |
| **7** | `POST` | `/api/ventas` | `venta`, `facturacion`, `reportes` | Crea y confirma una venta, descuenta stock, emite factura con IVA 15 % y la registra (`201` / `400`). |
| **8** | `GET` | `/api/facturas` | `facturacion`, `reportes` | Devuelve el historial cronológico de comprobantes emitidos. |
| **9** | `GET` | `/api/reportes/ventas` | `reportes` | Consolida el número de facturas y la recaudación total con IVA. |
| **10** | `GET` | `/api/reportes/inventario` | `reportes` | Audita el stock de cada artículo (`OK`, `STOCK BAJO (REORDENAR)` o `AGOTADO`). |

---

## 4. Decisiones Técnicas Clave

* **Polimorfismo con `Vendible`:** Permite que `Inventario`, `Venta` y `ReporteGeneral` operen sobre prendas y accesorios sin duplicar lógica.
* **Estructuras de datos según acceso:** `map[string]Vendible` en `Inventario` para búsqueda directa en $O(1)$ por SKU y `slice` (`[]ItemVenta`, `[]*Factura`) para preservar el orden cronológico de ítems y facturas.
* **Concurrencia segura (`sync.RWMutex`):** Cada solicitud HTTP corre en su propia *goroutine*. Se utiliza `RLock()`/`RUnlock()` para consultas simultáneas (`GET`) y bloqueo exclusivo `Lock()`/`Unlock()` en escrituras (`POST`, `PUT`, `DELETE`) para evitar condiciones de carrera y sobreventas.
* **Integridad y GoDoc:** Todos los constructores (`NewPrenda`, `NewAccesorio`, `NewVenta`, `NewFactura`, `NewReporteGeneral`) propagan errores sin descartes (`_`), `RegistrarProducto` rechaza punteros `nil` tipados y todos los identificadores exportados cuentan con documentación estándar GoDoc.

---

## 5. Ejecución y Pruebas

### Levantar el servidor web
```bash
go run .
```
El servidor inicia en `http://localhost:8080` con un catálogo inicial precargado (`PRD-01`, `PRD-02`, `ACC-01`).

### Ejecutar pruebas unitarias, HTTP (`httptest`) y concurrencia
```bash
# Ejecutar toda la suite de pruebas
go test -v ./...

# Ejecutar con el detector oficial de condiciones de carrera
go test -race -v ./...

# Consultar la documentación GoDoc generada
go doc -all tienda-ropa/inventario
```
