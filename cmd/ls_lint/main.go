package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/loeffel-io/ls-lint/v2/internal/config"
	"github.com/loeffel-io/ls-lint/v2/internal/debug"
	_flag "github.com/loeffel-io/ls-lint/v2/internal/flag"
	"github.com/loeffel-io/ls-lint/v2/internal/linter"
	"github.com/loeffel-io/ls-lint/v2/internal/rule"
	"go.yaml.in/yaml/v3"
)

var Version = "dev"

func main() {
	var err error
	exitCode := 0
	writer := os.Stdout
	flags := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	flagWorkdir := flags.String("workdir", ".", "change working directory before executing the given subcommand")
	flagErrorOutputFormat := flags.String("error-output-format", "text", "use a specific error output format (text, json)")
	flagWarn := flags.Bool("warn", false, "write lint errors to stdout instead of stderr (exit 0)")
	flagStdin := flags.Bool("stdin", false, "read file and dir paths from stdin, one per line (for example git ls-files)")
	flagDebug := flags.Bool("debug", false, "write debug informations to stdout")
	flagVersion := flags.Bool("version", false, "prints version information for ls-lint")

	var flagConfig _flag.Config
	flags.Var(&flagConfig, "config", "ls-lint config file path(s)")

	flags.Usage = func() {
		if _, err = fmt.Fprintln(flags.Output(), "ls-lint [options] [file|dir]*"); err != nil {
			log.Fatal(err)
		}

		if _, err = fmt.Fprintln(flags.Output(), "Options: "); err != nil {
			log.Fatal(err)
		}

		flags.PrintDefaults()
	}

	if err = flags.Parse(os.Args[1:]); err != nil {
		log.Fatal(err)
	}

	if *flagVersion {
		fmt.Printf("ls-lint %s\ngo %s\n", Version, runtime.Version())
		os.Exit(0)
	}

	if len(flagConfig) == 0 {
		flagConfig = _flag.Config{".ls-lint.yml"}
	}

	filesystem := os.DirFS(*flagWorkdir)

	var absWorkdir string
	if absWorkdir, err = filepath.Abs(*flagWorkdir); err != nil {
		log.Fatal(err)
	}

	args := flags.Args()
	if *flagStdin {
		var stdinPaths []string
		if stdinPaths, err = readStdinPaths(os.Stdin); err != nil {
			log.Fatal(err)
		}

		// nothing on stdin means there is nothing to lint, not
		// everything, so a hook running ls-lint on an empty list
		// does not fall back to linting the whole tree
		if len(stdinPaths) == 0 {
			os.Exit(0)
		}

		args = append(args, stdinPaths...)
	}

	var paths map[string]struct{}
	if paths, err = normalizePaths(absWorkdir, args); err != nil {
		log.Fatal(err)
	}

	lslintConfig := config.NewConfig(make(config.Ls), make([]string, 0))
	for _, c := range flagConfig {
		tmpLslintConfig := config.NewConfig(nil, nil)
		var tmpConfigBytes []byte

		if tmpConfigBytes, err = os.ReadFile(c); err != nil {
			log.Fatal(err)
		}

		if err = yaml.Unmarshal(tmpConfigBytes, tmpLslintConfig); err != nil {
			log.Fatal(err)
		}

		maps.Copy(lslintConfig.GetLs(), tmpLslintConfig.GetLs())
		lslintConfig.Ignore = append(lslintConfig.Ignore, tmpLslintConfig.GetIgnore()...)
		slices.Sort(lslintConfig.Ignore)
		lslintConfig.Ignore = slices.Compact(lslintConfig.Ignore)
	}

	lslintLinter := linter.NewLinter(
		".",
		lslintConfig,
		debug.NewStatistic(),
		make([]*rule.Error, 0),
	)

	if err = lslintLinter.Run(filesystem, paths, *flagDebug); err != nil {
		log.Fatal(err)
	}

	ruleErrors := lslintLinter.GetErrors()

	if len(ruleErrors) == 0 {
		os.Exit(exitCode)
	}

	if !*flagWarn {
		writer = os.Stderr
		exitCode = 1
	}

	switch *flagErrorOutputFormat {
	case "json":
		errIndex := make(map[string]map[string][]string, len(lslintLinter.GetErrors()))
		for _, ruleErr := range lslintLinter.GetErrors() {
			path := ruleErr.GetPath()
			if path == "" {
				path = "."
			}

			if _, ok := errIndex[path]; !ok {
				errIndex[path] = make(map[string][]string)
			}

			for _, errRule := range ruleErr.GetRules() {
				if !ruleErr.IsDir() && errRule.GetName() == "exists" {
					continue
				}

				errIndex[path][ruleErr.GetExt()] = append(errIndex[path][ruleErr.GetExt()], errRule.GetErrorMessage())
			}
		}

		var jsonStr []byte
		if jsonStr, err = json.Marshal(errIndex); err != nil {
			log.Fatal(err)
		}

		if _, err = fmt.Fprintln(writer, string(jsonStr)); err != nil {
			log.Fatal(err)
		}
	default:
		for _, ruleErr := range lslintLinter.GetErrors() {
			var ruleMessages []string

			path := ruleErr.GetPath()
			if path == "" {
				path = "."
			}

			for _, errRule := range ruleErr.GetRules() {
				if !ruleErr.IsDir() && errRule.GetName() == "exists" {
					continue
				}

				ruleMessages = append(ruleMessages, errRule.GetErrorMessage())
			}

			if _, err = fmt.Fprintf(writer, "%s failed for `%s` rules: %s\n", path, ruleErr.GetExt(), strings.Join(ruleMessages, " | ")); err != nil {
				log.Fatal(err)
			}
		}
	}

	os.Exit(exitCode)
}

// readStdinPaths reads one path per line, skipping blank lines and
// trimming surrounding space and CR leftovers from CRLF input.
func readStdinPaths(reader io.Reader) ([]string, error) {
	var paths []string

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		if path := strings.TrimSpace(scanner.Text()); path != "" {
			paths = append(paths, path)
		}
	}

	return paths, scanner.Err()
}

func normalizePaths(
	absWorkdir string,
	args []string,
) (map[string]struct{}, error) {
	if len(args) == 0 {
		return nil, nil
	}

	paths := make(map[string]struct{}, len(args))
	for _, path := range args {
		if filepath.IsAbs(path) {
			var err error
			if path, err = filepath.Rel(absWorkdir, path); err != nil {
				return nil, err
			}
		}

		path = filepath.Clean(path)
		if !filepath.IsLocal(path) {
			return nil, fmt.Errorf("%q is outside of workdir %q", path, absWorkdir)
		}

		path = filepath.ToSlash(path)
		if path == "." {
			return nil, nil
		}

		paths[path] = struct{}{}
	}

	return paths, nil
}
