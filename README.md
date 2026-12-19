# common-validations

Paquete Go con validaciones comunes reutilizables para aplicaciones.

## Requisitos

- Go compatible con la versión declarada en `go.mod`

## Instalación

Desde el directorio de tu módulo Go:

```bash
go get github.com/engeldevelopment/common-validations
```

## Uso

Importa el paquete y valida un número de cuenta con `IsAccountNumber`:

```go
package main

import (
	"fmt"

	commonvalidations "github.com/engeldevelopment/common-validations"
)

func main() {
	err := commonvalidations.IsAccountNumber("12345678910")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Valid account number")
}
```

## API

### `IsAccountNumber(value string) error`

Comprueba que `value` contenga únicamente dígitos y que su longitud esté entre 10 y 20 caracteres, ambos límites incluidos.

- Devuelve `nil` cuando la longitud es válida.
- Devuelve `ErrInvalidAccountNumber` si `value` contiene caracteres que no sean dígitos o no pueda convertirse a un número válido.
- Devuelve `ErrInvalidAccountNumberLength` si la longitud es menor a 10 o mayor a 20.

> Esta función no aplica una regla específica de banco o país ni calcula dígitos de control.

## Pruebas

Ejecuta todas las pruebas del módulo:

```bash
go test ./...
```

## Releases

Al fusionar cambios en `main`, el workflow de release crea automáticamente una versión semántica según los commits:

- `BREAKING CHANGE` o un tipo con `!` incrementa la versión mayor.
- `feat` incrementa la versión menor.
- Los demás commits incrementan la versión parche.

El workflow actualiza `CHANGELOG.md`, crea el tag correspondiente y publica una GitHub Release.

## Desarrollo

Las pruebas viven en `common-validations_test.go` y usan el paquete externo `commonvalidations_test`.

Al modificar una validación:

1. Agrega o actualiza pruebas que cubran los límites válidos e inválidos.
2. Mantén los nombres y la firma de la API pública.
3. Ejecuta `gofmt` y `go test ./...`.