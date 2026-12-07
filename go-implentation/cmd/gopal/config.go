package main

// The config:* commands (doc 10 Stage 3), drush's counterparts on the site's database
// configuration (config.storage, the `config` table):
//
//	gopal config:export -dir DIR      write the active configuration to DIR (drush cex)
//	gopal config:import -dir DIR      import DIR into the active configuration (drush cim)
//	gopal config:get NAME [KEY]       print an object, or one of its values, as YAML
//	gopal config:set NAME KEY VALUE   set a value (cast to the schema's type) and save
//
// They take the database flags and -drupal-root (the schema files) like the other commands.

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/Rational-Boxes/GoPal/go-implentation/component/phparray"
	"github.com/Rational-Boxes/GoPal/go-implentation/component/serialization"
	"github.com/Rational-Boxes/GoPal/go-implentation/core/config"
	"github.com/Rational-Boxes/GoPal/go-implentation/internal/site"
	configmodule "github.com/Rational-Boxes/GoPal/go-implentation/modules/config"
)

// configCommand runs a config:* command; out is where its output goes.
func configCommand(name string, args []string, out io.Writer) error {
	// Arguments may come before or after the flags.
	var positional, flags []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && i+1 < len(args) && takesValue(a) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		positional = append(positional, a)
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	o := commonFlags(fs)
	dir := fs.String("dir", "", "the configuration directory (config:export, config:import)")
	partial := fs.Bool("partial", false, "config:import: only add and update, do not delete (StorageReplaceDataWrapper)")
	inputFormat := fs.String("input-format", "string", "config:set: the value's format, string or yaml")
	if err := fs.Parse(flags); err != nil {
		return err
	}
	positional = append(positional, fs.Args()...)
	ctx := context.Background()
	conn, err := o.connect(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	exists, err := conn.Schema().TableExists(ctx, site.ConfigTable, true)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("the site has no config table: run `gopal install`")
	}
	cs := site.NewConfigServices(conn, o.moduleSource())
	switch name {
	case "config:export":
		if *dir == "" {
			return errors.New("config:export needs -dir DIR")
		}
		return configExport(ctx, cs, *dir, out)
	case "config:import":
		if *dir == "" {
			return errors.New("config:import needs -dir DIR")
		}
		return configImport(ctx, cs, *dir, *partial, out)
	case "config:get":
		if len(positional) < 1 || len(positional) > 2 {
			return errors.New("usage: gopal config:get NAME [KEY]")
		}
		key := ""
		if len(positional) == 2 {
			key = positional[1]
		}
		return configGet(ctx, cs, positional[0], key, out)
	case "config:set":
		if len(positional) != 3 {
			return errors.New("usage: gopal config:set NAME KEY VALUE")
		}
		return configSet(ctx, cs, positional[0], positional[1], positional[2], *inputFormat, out)
	}
	return fmt.Errorf("unknown command %s", name)
}

// takesValue is whether a flag is followed by its value (the boolean flags are not).
func takesValue(arg string) bool {
	name := strings.TrimLeft(arg, "-")
	return name != "partial"
}

// configChangesTable is ConfigCommands::configChangesTable() without colour, rendered as
// Symfony's default table style.
func configChangesTable(ctx context.Context, comparer *config.StorageComparer, out io.Writer) error {
	collections, err := comparer.AllCollectionNames(ctx, true)
	if err != nil {
		return err
	}
	rows := [][3]string{}
	for _, c := range collections {
		cl := comparer.Changelist(c)
		for _, op := range []string{"create", "update", "delete", "rename"} {
			for _, n := range cl.Op(op) {
				rows = append(rows, [3]string{c, n, strings.ToUpper(op[:1]) + op[1:]})
			}
		}
	}
	renderTable(out, [3]string{"Collection", "Config", "Operation"}, rows)
	return nil
}

func renderTable(out io.Writer, headers [3]string, rows [][3]string) {
	widths := [3]int{}
	for i, h := range headers {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, r := range rows {
		for i, c := range r {
			widths[i] = max(widths[i], utf8.RuneCountInString(c))
		}
	}
	sep := "+"
	for _, w := range widths {
		sep += strings.Repeat("-", w+2) + "+"
	}
	line := func(cells [3]string) string {
		s := "|"
		for i, c := range cells {
			s += " " + c + strings.Repeat(" ", widths[i]-utf8.RuneCountInString(c)) + " |"
		}
		return s
	}
	fmt.Fprintln(out, " "+sep)
	fmt.Fprintln(out, " "+line(headers))
	fmt.Fprintln(out, " "+sep)
	for _, r := range rows {
		fmt.Fprintln(out, " "+line(r))
	}
	fmt.Fprintln(out, " "+sep)
}

// configExport is ConfigExportCommands::export() with -y: the export storage copied to
// dir, every collection, after its .yml files are deleted.
func configExport(ctx context.Context, cs *site.ConfigServices, dir string, out io.Writer) error {
	source := cs.ExportStorage()
	destination := config.NewFileStorage(dir, config.DefaultCollection)
	if existing, err := destination.ListAll(ctx, ""); err != nil {
		return err
	} else if len(existing) > 0 {
		comparer := config.NewStorageComparer(source, destination)
		if err := comparer.CreateChangelist(ctx); err != nil {
			return err
		}
		has, err := comparer.HasChanges(ctx)
		if err != nil {
			return err
		}
		if !has {
			fmt.Fprintf(out, " [notice] The active configuration is identical to the configuration in the export directory (%s).\n", dir)
			return nil
		}
		fmt.Fprint(out, "Differences of the active config to the export directory:\n\n")
		if err := configChangesTable(ctx, comparer, out); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(dir, 0o775); err != nil {
		return err
	}
	// Only delete .yml files, and not .htaccess or .git.
	collections, err := destination.AllCollectionNames(ctx)
	if err != nil {
		return err
	}
	for _, c := range append([]string{config.DefaultCollection}, collections...) {
		if _, err := destination.CreateCollection(c).DeleteAll(ctx, ""); err != nil {
			return err
		}
	}
	// ConfigCommands::copyConfig(): every object of every collection.
	sourceCollections, err := source.AllCollectionNames(ctx)
	if err != nil {
		return err
	}
	for _, c := range append([]string{config.DefaultCollection}, sourceCollections...) {
		src, dst := source.CreateCollection(c), destination.CreateCollection(c)
		names, err := src.ListAll(ctx, "")
		if err != nil {
			return err
		}
		for _, n := range names {
			data, err := src.Read(ctx, n)
			if err != nil {
				return err
			}
			if _, err := dst.Write(ctx, n, data); err != nil {
				return err
			}
		}
	}
	fmt.Fprintf(out, " [success] Configuration successfully exported to %s.\n", dir)
	return nil
}

// configImport is ConfigImportCommands::import() with -y and doImport().
func configImport(ctx context.Context, cs *site.ConfigServices, dir string, partial bool, out io.Writer) error {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return errors.New("The source directory does not exist.")
	}
	var source config.Storage = config.NewFileStorage(dir, config.DefaultCollection)
	if partial {
		replacement := configmodule.NewStorageReplaceDataWrapper(cs.Active, config.DefaultCollection)
		names, err := source.ListAll(ctx, "")
		if err != nil {
			return err
		}
		for _, n := range names {
			data, err := source.Read(ctx, n)
			if err != nil {
				return err
			}
			replacement.ReplaceData(n, data)
		}
		source = replacement
	} else {
		var err error
		if source, err = cs.ImportTransformer().Transform(ctx, source); err != nil {
			return err
		}
	}
	importer, err := cs.NewImporter(ctx, source)
	if err != nil {
		return err
	}
	comparer := importer.StorageComparer()
	has, err := comparer.HasChanges(ctx)
	if err != nil {
		return err
	}
	if !has {
		fmt.Fprintln(out, " [notice] There are no changes to import.")
		return nil
	}
	if err := configChangesTable(ctx, comparer, out); err != nil {
		return err
	}
	failed := func() error {
		return fmt.Errorf("The import failed due to the following reasons:\n%s", strings.Join(importer.Errors(), "\n"))
	}
	if already, err := importer.AlreadyImporting(ctx); err != nil {
		return err
	} else if already {
		fmt.Fprintln(out, " [warning] Another request may be synchronizing configuration already.")
		return nil
	}
	if pending, err := importer.HasUnprocessedConfigurationChanges(ctx); err != nil {
		return err
	} else if pending {
		steps, err := importer.Initialize(ctx)
		if errors.Is(err, config.ErrConfigImporter) {
			return failed()
		} else if err != nil {
			return err
		}
		for _, step := range steps {
			sc := &config.StepContext{Sandbox: map[string]any{}}
			for {
				if err := importer.DoSyncStep(ctx, step, sc); err != nil {
					return err
				}
				if sc.Message != "" {
					fmt.Fprintf(out, " [notice] %s\n", strings.Replace(sc.Message, "Synchronizing", "Synchronized", 1))
				}
				if sc.Finished >= 1 {
					break
				}
			}
		}
	}
	if len(importer.Errors()) > 0 {
		return failed()
	}
	fmt.Fprintln(out, " [success] The configuration was imported successfully.")
	return nil
}

// configGet is ConfigCommands::get() (active storage, without overrides), as YAML.
func configGet(ctx context.Context, cs *site.ConfigServices, name, key string, out io.Writer) error {
	if exists, err := cs.Active.Exists(ctx, name); err != nil {
		return err
	} else if !exists {
		return fmt.Errorf("Config %s does not exist", name)
	}
	c, err := cs.Factory.GetEditable(ctx, name)
	if err != nil {
		return err
	}
	value := c.Get(key)
	var data any = value
	if key != "" {
		data = phparray.Of(name+":"+key, value)
	}
	encoded, err := serialization.YAMLEncode(data)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, strings.TrimSuffix(encoded, "\n"))
	return nil
}

// configSet is ConfigCommands::set() with -y: "null" is NULL, "[]" an empty array, and
// with -input-format yaml the value is parsed. The save casts it to the schema's type.
func configSet(ctx context.Context, cs *site.ConfigServices, name, key, value, inputFormat string, out io.Writer) error {
	var data any = value
	if strings.ToLower(value) == "null" {
		data = nil
	}
	if value == "[]" {
		data = phparray.New()
	}
	if inputFormat == "yaml" {
		parsed, err := serialization.YAMLDecode(value)
		if err != nil {
			return err
		}
		data = parsed
	}
	c, err := cs.Factory.GetEditable(ctx, name)
	if err != nil {
		return err
	}
	if err := c.Set(key, data); err != nil {
		return err
	}
	if err := c.Save(ctx); err != nil {
		return err
	}
	return nil
}
