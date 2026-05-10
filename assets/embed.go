package assets

import "embed"

// Files contains the molecule and font assets needed by the captcha service.
//
//go:embed mol/*.mol ttf/Roboto-Regular.ttf
var Files embed.FS
