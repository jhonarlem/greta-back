package mensajes

// El framework trae los mensajes de validacion en ingles
// Estos textos se pasan a cada regla con Message y Label
// No es un archivo de idioma global como en Laravel PHP
const (
	Requerido          = "El campo :attribute es obligatorio"
	EmailInvalido      = "El campo :attribute debe ser un correo válido"
	Maximo             = "El campo :attribute no puede tener más de :max caracteres"
	CorreoDuplicado    = "El correo ya está registrado"
	RolInvalido        = "El rol debe ser admin, veterinario o propietario"
	PasswordCorta      = "La contraseña debe tener al menos 8 caracteres"
	PasswordLarga      = "La contraseña es demasiado larga"
	PasswordNoCoincide = "La confirmación de la contraseña no coincide"
)
