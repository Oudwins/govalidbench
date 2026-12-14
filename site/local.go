// Package site embeds the local experiment view without the public data.
package site

import _ "embed"

//go:embed style.css
var Style string

//go:embed history.html
var History string
