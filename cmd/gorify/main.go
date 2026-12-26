package main

import "github.com/cookiengineer/gorify/internal/lint"
import "encoding/json"
import "flag"
import "fmt"
import "os"
import "sort"

func main() {

	list := flag.Bool("list", false, "list available rules")
	json_output := flag.Bool("json", false, "emit JSON diagnostics")

	flag.Parse()

	root := "."

	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}

	if *list == true {

		printRules()
		return

	}

	context, err0 := lint.Load(root, true)

	if err0 != nil {

		fmt.Fprintf(os.Stderr, "gorify: %s\n", err0.Error())
		os.Exit(2)

	}

	for _, parse_error := range context.ParseErrors {
		fmt.Fprintf(os.Stderr, "gorify: parse error: %s\n", parse_error)
	}

	diagnostics := context.Run(nil)

	if *json_output == true {
		printJSON(diagnostics)
	} else {
		printText(diagnostics)
	}

	if len(diagnostics) > 0 {
		os.Exit(1)
	}

}

func printRules() {

	entries := lint.ListRules()

	sort.Slice(entries, func(a int, b int) bool {
		return entries[a].ID < entries[b].ID
	})

	for _, item := range entries {
		fmt.Printf("%-28s %s\n", item.ID, item.Summary)
	}

}

func printText(diagnostics []lint.Diagnostic) {

	for _, diagnostic := range diagnostics {
		fmt.Println(diagnostic.String())
	}

	counts := make(map[string]int)

	for _, diagnostic := range diagnostics {
		counts[diagnostic.Rule]++
	}

	keys := make([]string, 0, len(counts))

	for key := range counts {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	if len(diagnostics) > 0 {
		fmt.Fprintln(os.Stdout, "")
	}

	for _, key := range keys {
		fmt.Printf("%5d  %s\n", counts[key], key)
	}

	fmt.Printf("\n%d errors\n", len(diagnostics))

}

func printJSON(diagnostics []lint.Diagnostic) {

	output := make([]jsonDiagnostic, 0, len(diagnostics))

	for _, diagnostic := range diagnostics {
		output = append(output, jsonDiagnostic{
			File:    diagnostic.Position.Filename,
			Line:    diagnostic.Position.Line,
			Column:  diagnostic.Position.Column,
			Rule:    diagnostic.Rule,
			Message: diagnostic.Message,
		})
	}

	encoded, err := json.MarshalIndent(output, "", "\t")

	if err != nil {

		fmt.Fprintf(os.Stderr, "gorify: %s\n", err.Error())
		return

	}

	fmt.Println(string(encoded))

}
