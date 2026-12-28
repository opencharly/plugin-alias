package alias

import (
	"os"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/opencharly/spec/schemacompose"
)

// TestAliasSubcommandIsACommandTable validates the schema the way core's definedCommand reads it: the
// plugin module composed with the spec schema, #AliasSubcommand unified with spec's #CommandTable form
// (D-SCH-10, D-CLI-8), with every row the alias CLI serves.
func TestAliasSubcommandIsACommandTable(t *testing.T) {
	ctx := cuecontext.New()
	schema, err := schemacompose.ServedSchema(ctx, os.DirFS("."), "schema")
	if err != nil {
		t.Fatal(err)
	}
	forms, err := schemacompose.ServedText(ctx, "import \"github.com/opencharly/spec/schema\"\n\ntable: schema.#CommandTable\n")
	if err != nil {
		t.Fatal(err)
	}
	defined := schema.LookupPath(cue.ParsePath("#AliasSubcommand"))
	if !defined.Exists() {
		t.Fatal("the module does not define #AliasSubcommand")
	}
	if err := defined.Unify(forms.LookupPath(cue.ParsePath("table"))).Validate(); err != nil {
		t.Fatalf("#AliasSubcommand is no #CommandTable: %v", err)
	}
	for _, row := range []string{"add", "install", "list", "remove", "uninstall"} {
		if !defined.LookupPath(cue.ParsePath(row)).Exists() {
			t.Errorf("row %q is missing", row)
		}
	}
}

// TestCommandDefinitionCarriesDocsAndTheSchemaDefault pins D-CLI-8 and D-LAW-5 on the served schema: every row and
// argument has its doc comment, and `dest` declares the one default the command uses.
func TestCommandDefinitionCarriesDocsAndTheSchemaDefault(t *testing.T) {
	ctx := cuecontext.New()
	schema, err := schemacompose.ServedSchema(ctx, os.DirFS("."), "schema")
	if err != nil {
		t.Fatal(err)
	}
	def := schema.LookupPath(cue.ParsePath("#AliasSubcommand"))
	if len(def.Doc()) == 0 {
		t.Error("#AliasSubcommand has no doc comment")
	}
	rows, err := def.Fields()
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		row := rows.Value()
		if len(row.Doc()) == 0 {
			t.Errorf("row %q has no doc comment", rows.Selector().Unquoted())
		}
		args, err := row.LookupPath(cue.ParsePath("argument")).Fields(cue.Optional(true))
		if err != nil {
			t.Fatal(err)
		}
		for args.Next() {
			arg := args.Value()
			if len(arg.Doc()) == 0 {
				t.Errorf("row %q argument %q has no doc comment", rows.Selector().Unquoted(), args.Selector().Unquoted())
			}
			if args.Selector().Unquoted() == "dest" {
				d, ok := arg.Default()
				if got, _ := d.String(); !ok || got != "~/.local/bin" {
					t.Errorf("argument dest default = %q (%v), want ~/.local/bin", got, ok)
				}
			}
		}
	}
}
