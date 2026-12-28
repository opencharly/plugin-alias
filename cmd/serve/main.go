// Command serve is the plugin process: it serves the method table on the descriptors core hands it
// (D-PROTO-2). Direct invocation refuses every row, because the plugin has no CLI of its own.
package main

import (
	alias "github.com/opencharly/plugin-alias"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(alias.NewServer(), alias.CLIMain) }
