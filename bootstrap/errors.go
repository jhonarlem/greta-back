package bootstrap

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/web"
)

type validationErrorResponse struct {
	Message string              `json:"message"`
	Errors  map[string][]string `json:"errors"`
}

// renderError traduce el resumen de validacion y los errores HTTP simples
// Los mensajes propios que vienen de web.Abortf se dejan tal cual
func renderError(r *web.Request, err error) *web.Response {
	if !r.ExpectsJSON() {
		return nil
	}

	var input *web.InputError
	if errors.As(err, &input) {
		fields := make(map[string][]string, len(input.Fields))
		first := ""
		count := 0

		for _, field := range input.Fields {
			fields[field.Field] = field.Messages
			if first == "" && len(field.Messages) > 0 {
				first = field.Messages[0]
			}
			count += len(field.Messages)
		}

		return web.JSON(validationErrorResponse{
			Message: validationSummary(first, count),
			Errors:  fields,
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	status := web.StatusOf(err)
	if status < 400 {
		return nil
	}

	var appErr *web.Error
	if errors.As(err, &appErr) && appErr.Message != "" {
		return web.JSON(map[string]string{"message": appErr.Message}).WithStatus(status)
	}
	if status >= 500 {
		return web.JSON(map[string]string{"message": "Error interno del servidor"}).WithStatus(status)
	}

	return web.JSON(map[string]string{"message": httpMessage(status)}).WithStatus(status)
}

func validationSummary(first string, count int) string {
	switch {
	case first == "":
		return "Los datos enviados no son válidos"
	case count <= 1:
		return first
	case count == 2:
		return first + " (y 1 error más)"
	default:
		return fmt.Sprintf("%s (y %d errores más)", first, count-1)
	}
}

func httpMessage(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "Solicitud inválida"
	case http.StatusUnauthorized:
		return "No autenticado"
	case http.StatusForbidden:
		return "No autorizado"
	case http.StatusNotFound:
		return "No encontrado"
	case http.StatusMethodNotAllowed:
		return "Método no permitido"
	case http.StatusConflict:
		return "Conflicto"
	case http.StatusUnprocessableEntity:
		return "Los datos enviados no son válidos"
	case http.StatusTooManyRequests:
		return "Demasiadas solicitudes"
	default:
		return "La solicitud no se pudo procesar"
	}
}
