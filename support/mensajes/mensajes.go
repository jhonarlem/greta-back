package mensajes

// El framework trae los mensajes de validacion en ingles
// Estos textos se pasan a cada regla con Message y Label
// No es un archivo de idioma global como en Laravel PHP
const (
	Requerido          = "El campo :attribute es obligatorio"
	EmailInvalido      = "El campo :attribute debe ser un correo válido"
	Maximo             = "El campo :attribute no puede tener más de :max caracteres"
	CorreoDuplicado    = "El correo ya está registrado"
	DocumentoDuplicado = "El documento ya está registrado"
	UsuarioDuplicado   = "El usuario ya está vinculado a otro tercero"
	RolesRequeridos    = "El tercero debe tener al menos un rol"
	DocumentoInvalido  = "El tipo de documento no es válido"
	DigitoInvalido     = "El dígito de verificación debe estar entre 0 y 9"
	DigitoEntero       = "El dígito de verificación debe ser un número entero"
	MunicipioInvalido  = "El municipio no es válido"
	MunicipioNoExiste  = "El municipio no existe"
	UsuarioInvalido    = "El usuario no es válido"
	UsuarioNoExiste    = "El usuario no existe"
	BooleanoInvalido   = "El campo :attribute debe ser verdadero o falso"
	RolInvalido        = "El rol debe ser admin, veterinario o propietario"
	PasswordCorta      = "La contraseña debe tener al menos 8 caracteres"
	PasswordLarga      = "La contraseña es demasiado larga"
	PasswordNoCoincide = "La confirmación de la contraseña no coincide"
)
