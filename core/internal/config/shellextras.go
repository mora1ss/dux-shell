package config

import _ "embed"

//go:embed embedded/fastfetch/config.jsonc
var FastfetchConfig string

//go:embed embedded/fastfetch/ascii.txt
var FastfetchAscii string

//go:embed embedded/fastfetch/ascii-narrow.txt
var FastfetchAsciiNarrow string

//go:embed embedded/config.fish
var FishConfig string
