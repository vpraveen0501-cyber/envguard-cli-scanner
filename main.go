package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"github.com/ashok/envguard-cli-scanner/internal/scanner"
	"github.com/olekukonko/tablewriter"
)

func main() {
	format := flag.String("format", "text", "Output format (text, json, table)")
	concurrency := flag.Int("concurrency", 4, "Number of parallel workers")
	flag.Parse()

	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}

	findings, err := scanner.ScanDirectory(dir, *concurrency)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	renderFindings(findings, *format)

	if len(findings) > 0 {
		os.Exit(1)
	}
}

func renderFindings(findings []scanner.Finding, format string) {
	switch format {
	case "json":
		data, err := json.MarshalIndent(findings, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error marshalling JSON: %v\n", err)
			return
		}
		fmt.Println(string(data))
	case "table":
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"Severity", "File", "Rule", "Line"})
		for _, f := range findings {
			table.Append([]string{f.Severity, f.File, f.RuleName, fmt.Sprintf("%d", f.Line)})
		}
		table.Render()
	default:
		if len(findings) == 0 {
			fmt.Println("No secrets found. Clean!")
			return
		}
		fmt.Printf("Found %d secrets:\n", len(findings))
		for _, f := range findings {
			fmt.Printf("[%s] %s: %s (Line %d)\n", f.Severity, f.File, f.RuleName, f.Line)
		}
	}
}
