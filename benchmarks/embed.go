// Package benchmarks supplies the same fixtures to the standalone local runner.
package benchmarks

import "embed"

//go:embed suite.json testdata
var Files embed.FS
