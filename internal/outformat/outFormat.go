package outformat

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/analyzer"
)

func OutputFormat(statistics []analyzer.Stats, format string, orderBy string) error {
	сomp := Comparator(orderBy)

	sort.SliceStable(statistics, func(a, b int) bool {
		return сomp(&statistics[a], &statistics[b]) < 0
	})

	switch format {
	case "csv":
		cs := csv.NewWriter(os.Stdout)
		matrix := make([][]string, len(statistics)+1)

		matrix[0] = []string{"Name", "Lines", "Commits", "Files"}
		for i, stat := range statistics {
			matrix[i+1] = []string{
				stat.Name,
				fmt.Sprintf("%d", stat.Lines),
				fmt.Sprintf("%d", stat.Commits),
				fmt.Sprintf("%d", stat.Files),
			}
		}

		return cs.WriteAll(matrix)
	case "json":
		js := json.NewEncoder(os.Stdout)
		js.SetIndent("", "    ")

		return js.Encode(statistics)
	case "json-lines":
		js := json.NewEncoder(os.Stdout)
		for _, stat := range statistics {
			err := js.Encode(stat)
			if err != nil {
				return fmt.Errorf("failed to encode")
			}
		}

		return nil
	default:
		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
		fmt.Fprintln(tw, "Name\tLines\tCommits\tFiles")

		for _, stat := range statistics {
			fmt.Fprintf(tw, "%s\t%d\t%d\t%d\n", stat.Name, stat.Lines, stat.Commits, stat.Files)
		}

		return tw.Flush()
	}
}

func Comparator(key string) func(a, b *analyzer.Stats) int {
	var priority []string

	switch key {
	case "commits":
		priority = []string{"commits", "lines", "files"}
	case "files":
		priority = []string{"files", "lines", "commits"}
	default:
		priority = []string{"lines", "commits", "files"}
	}

	return func(a, b *analyzer.Stats) int {
		for _, p := range priority {
			var difference int

			switch p {
			case "lines":
				difference = b.Lines - a.Lines
			case "commits":
				difference = b.Commits - a.Commits
			case "files":
				difference = b.Files - a.Files
			}

			if difference != 0 {
				return difference
			}
		}

		return strings.Compare(a.Name, b.Name)
	}
}
