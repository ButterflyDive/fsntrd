// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package templates

import "embed"

//go:embed builtin/markdown/*.md
var builtinFS embed.FS

func init() {
	if err := RegisterFS("", builtinFS, "builtin/markdown"); err != nil {
		panic(err)
	}
}
