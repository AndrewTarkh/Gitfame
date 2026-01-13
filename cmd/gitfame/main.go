//go:build !solution

package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/analyzer"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/flags"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/gitcommands"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/outformat"
)

type AllFlags struct {
	repository   string
	revision     string
	orderBy      string
	useCommitter bool
	format       string
	extensions   []string
	languages    []string
	exclude      []string
	restrictTo   []string
}

func validFormat(s string) error {
	switch s {
	case "tabular", "csv", "json", "json-lines":
		return nil
	default:
		return errors.New("invalid --format")
	}
}

func validOrder(s string) error {
	switch s {
	case "lines", "commits", "files":
		return nil
	default:
		return errors.New("invalid --order-by")
	}
}

func run(a AllFlags) error {
	filesL, err := gitcommands.FindFiles(a.repository, a.revision)
	if err != nil {
		return err
	}

	opts := flags.Options{
		Files:        filesL,
		Extensions:   a.extensions,
		Languages:    a.languages,
		ExcludeGlobs: a.exclude,
		StrictGlobs:  a.restrictTo,
	}

	pattern, err := flags.FiltFiles(opts)
	if err != nil {
		return err
	}

	analize, err := analyzer.Analyze(pattern, a.repository, a.revision, a.useCommitter)
	if err != nil {
		return err
	}

	err = outformat.OutputFormat(analize, a.format, a.orderBy)
	if err != nil {
		return err
	}

	return nil
}

func main() {
	var (
		repositoryF   string
		revisionF     string
		orderByF      string
		useCommitterF bool
		formatF       string
		extensionsF   []string
		languagesF    []string
		excludeF      []string
		restrictToF   []string
	)

	cc := &cobra.Command{
		Use: "gitfame",
		RunE: func(_ *cobra.Command, _ []string) error {
			err := validFormat(formatF)
			if err != nil {
				return err
			}

			err = validOrder(orderByF)
			if err != nil {
				return err
			}

			return run(AllFlags{
				repository:   repositoryF,
				revision:     revisionF,
				orderBy:      orderByF,
				useCommitter: useCommitterF,
				format:       formatF,
				extensions:   extensionsF,
				languages:    languagesF,
				exclude:      excludeF,
				restrictTo:   restrictToF,
			})
		},
	}

	f := cc.Flags()
	f.StringVar(&repositoryF, "repository", ".", "путь до Git репозитория")
	f.StringVar(&revisionF, "revision", "HEAD", "указатель на коммит")
	f.StringVar(&orderByF, "order-by", "lines", "ключ сортировки результатов")
	f.BoolVar(&useCommitterF, "use-committer", false, "замена коммитера на автора")
	f.StringVar(&formatF, "format", "tabular", "формат вывода")
	f.StringSliceVar(&extensionsF, "extensions", []string(nil), "список расширений")
	f.StringSliceVar(&languagesF, "languages", []string(nil), "список языков")
	f.StringSliceVar(&excludeF, "exclude", []string(nil), "набор исключающих паттернов")
	f.StringSliceVar(&restrictToF, "restrict-to", []string(nil),
		"набор паттернов, исключающий все файлы, не удовлетворяющие ни одному из паттернов набора")

	err := cc.Execute()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
