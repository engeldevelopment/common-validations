# AGENTS.md

## Propósito del repositorio

Este módulo Go proporciona funciones pequeñas y reutilizables de validación mediante el paquete `commonvalidations`.

- Módulo: `github.com/engeldevelopment/common-validations`
- Implementación: `common-validations.go`
- Pruebas: `common-validations_test.go`

## Comandos

Ejecuta el conjunto de pruebas completo desde la raíz del módulo:

```bash
go test ./...
```

Formatea el código Go solo cuando haya cambios en los archivos *.go:

```bash
gofmt -w .
```

## Convenciones

- Mantén la API pública compatible y documentada con comentarios GoDoc.
- Usa nombres de funciones explícitos en inglés, como `IsAccountNumber`.
- Las funciones de validación pueden devolver `(bool, error)`; conserva esta forma cuando sea apropiado para no romper consumidores.
- Usa errores descriptivos y estables; una prueba puede depender del error exacto.
- Las pruebas externas deben declarar `package commonvalidations_test` y importar el módulo con el alias `common`.
- Agrega casos de límite al modificar reglas de longitud o formato.
- Evita introducir dependencias externas sin una necesidad clara.

## Comportamiento actual

`IsAccountNumber(value)` acepta cadenas cuya longitud esté entre 10 y 20 caracteres. La implementación no valida actualmente que la cadena contenga solo dígitos ni calcula dígitos de control.

Al cambiar esta función, actualiza primero las pruebas y registra cualquier cambio de comportamiento en `README.md`, especialmente si se amplía o reduce la validación.
