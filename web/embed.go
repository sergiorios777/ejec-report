package web

import "embed"

// Files contiene todos los recursos estáticos y plantillas HTML embebidos en el binario
//
//go:embed static templates
var Files embed.FS
