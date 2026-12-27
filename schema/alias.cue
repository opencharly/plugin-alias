package schema

import "github.com/opencharly/spec/schema"

// Manage the host command aliases a deployment's stack declares (D-CANDY-12).
#AliasSubcommand: schema.#CommandTable & {
	// Install the aliases the stack of a deployment declares: one wrapper for each, running its command through
	// `charly cmd <deployment>`.
	install: {deadline: "1m", mutates: true, argument: close({
		// The deployment whose stack's aliases are installed.
		deployment!: string & !=""
		// Where the wrapper scripts are written (default ~/.local/bin).
		dest?: string
	}), place: ["deployment"]}
	// Add one explicit host alias for a deployment: a wrapper that runs the command through
	// `charly cmd <deployment>`.
	add: {deadline: "1m", mutates: true, argument: close({
		// The alias name, the command on the host.
		name!: string & !=""
		// The deployment the alias runs the command in.
		deployment!: string & !=""
		// The command inside the deployment (default: the alias name).
		command?: string & !=""
		// Where the wrapper script is written (default ~/.local/bin).
		dest?: string
	}), place: ["name", "deployment", "command"]}
	// List the installed aliases.
	list: {deadline: "1m", argument: close({
		// Where the wrapper scripts are (default ~/.local/bin).
		dest?: string
	})}
	// Remove one installed alias.
	remove: {deadline: "1m", mutates: true, argument: close({
		// The alias name to remove.
		name!: string & !=""
		// Where the wrapper script is (default ~/.local/bin).
		dest?: string
	}), place: ["name"]}
	// Remove every alias installed for a deployment.
	uninstall: {deadline: "1m", mutates: true, argument: close({
		// The deployment whose aliases are removed.
		deployment!: string & !=""
		// Where the wrapper scripts are (default ~/.local/bin).
		dest?: string
	}), place: ["deployment"]}
}
