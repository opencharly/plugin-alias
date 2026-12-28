// Package alias is the charly plugin owning the `charly alias` command (D-PLUG-1): the host command
// aliases a deployment's stack declares (D-CANDY-12). It serves the `subcommand:alias` key's `run` row
// on the one method table (D-PROTO-1) and answers `describe` with sdk.Meta (D-PROTO-5).
package alias

import (
	"context"
	"fmt"
	"os"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// Module is the plugin's Go module and the module its describe names (D-PROTO-5).
const Module = "github.com/opencharly/plugin-alias"

// NewMeta returns the describe half of this plugin's CharlyServer: the module and the methods per key, and
// nothing else (D-PROTO-5) — here the subcommand key `alias` with its `run` row. Core reads the plugin's CUE
// module from its repository (D-SCH-8).
func NewMeta() *sdk.Meta {
	d := spec.DescribeOutput{Module: Module}
	d.Method.Subcommand = map[string][]spec.Word{"alias": {"run"}}
	return sdk.NewMeta(d)
}

// server serves the rows of the `subcommand` role this plugin provides: sdk.Meta answers `describe`, and Run
// serves the `run` row.
type server struct{ *sdk.Meta }

// NewServer is the plugin's CharlyServer: the one constructor cmd/serve passes to transport.Main and a shared
// charly-lib registry names for this plugin.
func NewServer() pb.CharlyServer { return server{NewMeta()} }

// Run answers the `run` row of `subcommand:alias` (D-CLI-8): core reads the command line by the plugin's
// #AliasSubcommand definition and hands the parsed arguments by name under #RunInput.config.
func (server) Run(stream pb.Charly_RunServer) error {
	return sdk.ServeCommandTable(stream, "alias", runAlias)
}

// CLIMain is the command-mode entry when the binary is run directly, with no host service: it refuses every row,
// because the plugin serves the method table and has no direct CLI of its own.
func CLIMain(args []string) int {
	if err := runAliasCLI(context.Background(), args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
