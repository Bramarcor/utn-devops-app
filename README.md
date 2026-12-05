# utn-devops-app

Aplicación web en Go para la Práctica 2 (UTN DevOps).

## Qué hace

- Guarda datos de texto en PostgreSQL (tabla `data_devops`).
- Muestra el último dato guardado y permite buscar coincidencias.
- Escucha en el puerto `8080`.

## Endpoints

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/` | Página con el último dato y el buscador |
| POST | `/guardar` | Guarda un dato (`dato`) |
| GET | `/api/dato` | Último dato en JSON |
| GET | `/api/buscar?q=` | Búsqueda en JSON |

## Configuración

Variables de entorno: `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`.

## Ejecutar

```bash
go run .
```


Cambio test Jenkins
