package schema

import "github.com/opencharly/spec/schema"

// The arguments of `charly alias install`.
#AliasInstallArg: {
	// The deployment whose stack's aliases are installed.
	deployment!: string & !=""
	// Where the wrapper scripts are written.
	dest: *"~/.local/bin" | string
}

// The command `install`: the aliases the stack of a deployment declares.
#AliasInstallCommand: {
	deadline: "1m"
	mutates:  true
	argument: #AliasInstallArg
	place: ["deployment"]
}

// The arguments of `charly alias add`.
#AliasAddArg: {
	// The alias name, the command on the host.
	name!: string & !=""
	// The deployment the alias runs the command in.
	deployment!: string & !=""
	// The command inside the deployment (default: the alias name).
	command?: string & !=""
	// Where the wrapper script is written.
	dest: *"~/.local/bin" | string
}

// The command `add`: one explicit host alias for a deployment.
#AliasAddCommand: {
	deadline: "1m"
	mutates:  true
	argument: #AliasAddArg
	place: ["name", "deployment", "command"]
}

// The arguments of `charly alias list`.
#AliasListArg: {
	// Where the wrapper scripts are.
	dest: *"~/.local/bin" | string
}

// The command `list`: the installed aliases.
#AliasListCommand: {
	deadline: "1m"
	mutates:  false
	argument: #AliasListArg
}

// The arguments of `charly alias remove`.
#AliasRemoveArg: {
	// The alias name to remove.
	name!: string & !=""
	// Where the wrapper script is.
	dest: *"~/.local/bin" | string
}

// The command `remove`: one installed alias.
#AliasRemoveCommand: {
	deadline: "1m"
	mutates:  true
	argument: #AliasRemoveArg
	place: ["name"]
}

// The arguments of `charly alias uninstall`.
#AliasUninstallArg: {
	// The deployment whose aliases are removed.
	deployment!: string & !=""
	// Where the wrapper scripts are.
	dest: *"~/.local/bin" | string
}

// The command `uninstall`: every alias installed for a deployment.
#AliasUninstallCommand: {
	deadline: "1m"
	mutates:  true
	argument: #AliasUninstallArg
	place: ["deployment"]
}

// Manage the host command aliases a deployment's stack declares (D-CANDY-12).
#AliasSubcommand: schema.#CommandTable & {
	// Install the aliases the stack of a deployment declares: one wrapper for each, running its command through
	// `charly cmd <deployment>`.
	install: #AliasInstallCommand
	// Add one explicit host alias for a deployment: a wrapper that runs the command through
	// `charly cmd <deployment>`.
	add: #AliasAddCommand
	// List the installed aliases.
	list: #AliasListCommand
	// Remove one installed alias.
	remove: #AliasRemoveCommand
	// Remove every alias installed for a deployment.
	uninstall: #AliasUninstallCommand
}
