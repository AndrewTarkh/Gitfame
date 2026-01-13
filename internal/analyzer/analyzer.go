package analyzer

import (
	"context"
	"strconv"
	"strings"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/gitcommands"
	"golang.org/x/sync/errgroup"
)

type Stats struct {
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Commits int    `json:"commits"`
	Files   int    `json:"files"`
}

type fileResult struct {
	linesByAuthor   map[string]int
	commitsByAuthor map[string]map[string]struct{}
}

type Totals struct {
	Lines   map[string]int
	Commits map[string]map[string]struct{}
	Files   map[string]int
}

func mergeFRes(res fileResult, totals *Totals) {
	for author, lines := range res.linesByAuthor {
		totals.Lines[author] += lines
		totals.Files[author]++

		_, ok := totals.Commits[author]
		if !ok {
			totals.Commits[author] = make(map[string]struct{})
		}
	}

	for author, comit := range res.commitsByAuthor {
		_, ok := totals.Commits[author]
		if !ok {
			totals.Commits[author] = make(map[string]struct{})
		}

		for hash := range comit {
			totals.Commits[author][hash] = struct{}{}
		}
	}
}

func Analyze(
	files []string,
	repository string,
	revision string,
	useCommitter bool,
) ([]Stats, error) {
	g, _ := errgroup.WithContext(context.Background())

	ch := make(chan fileResult, 150)

	makeFileRes := func(file string) (fileResult, error) {
		linesByAuthor := make(map[string]int)
		commitsByAuthor := make(map[string]map[string]struct{})

		blame, err := gitcommands.Blame(file, repository, revision)
		if err != nil {
			return fileResult{}, err
		}

		if len(blame) == 0 {
			log, err := gitcommands.Log(file, repository, revision, useCommitter)
			if err != nil {
				return fileResult{}, err
			}

			hash, author, err := parseLog(log[0])
			if err != nil {
				return fileResult{}, err
			}

			linesByAuthor[author] = 0
			commitsByAuthor[author] = map[string]struct{}{hash: {}}

			return fileResult{linesByAuthor, commitsByAuthor}, nil
		}

		heading := true

		var (
			lines int
			hash  string
		)

		hashOwner := make(map[string]string)

		i := 0
		for i < len(blame) {
			if heading {
				h, s, err := parseBlame(blame[i])
				if err != nil {
					return fileResult{}, err
				}

				hash = h
				lines = s

				author, ok := hashOwner[hash]
				if ok {
					linesByAuthor[author] += lines
					i += lines * 2

					continue
				}

				heading = false
				i++

				continue
			}

			if strings.HasPrefix(blame[i], "filename ") {
				author, ok := hashOwner[hash]
				if ok {
					linesByAuthor[author] += lines
				}

				heading = true
				i += lines * 2

				continue
			}

			var prefix string
			if useCommitter {
				prefix = "committer "
			} else {
				prefix = "author "
			}

			if strings.HasPrefix(blame[i], prefix) {
				author := strings.TrimSpace(strings.TrimPrefix(blame[i], prefix))

				m, ok := commitsByAuthor[author]
				if !ok {
					m = make(map[string]struct{})
					commitsByAuthor[author] = m
				}

				m[hash] = struct{}{}
				hashOwner[hash] = author
			}

			i++
		}

		return fileResult{linesByAuthor, commitsByAuthor}, nil
	}

	for _, file := range files {
		f := file

		g.Go(func() error {
			res, err := makeFileRes(f)
			if err != nil {
				return err
			}

			ch <- res

			return nil
		})
	}

	errCh := make(chan error, 1)

	go func() {
		errCh <- g.Wait()

		close(ch)
		close(errCh)
	}()

	totals := Totals{
		Lines:   make(map[string]int),
		Commits: make(map[string]map[string]struct{}),
		Files:   make(map[string]int),
	}

	for res := range ch {
		mergeFRes(res, &totals)
	}

	err := <-errCh
	if err != nil {
		return nil, err
	}

	out := make([]Stats, 0)

	for author, lines := range totals.Lines {
		stat := Stats{
			Name:    author,
			Lines:   lines,
			Files:   totals.Files[author],
			Commits: len(totals.Commits[author]),
		}
		out = append(out, stat)
	}

	return out, nil
}

func parseBlame(line string) (string, int, error) {
	parts := strings.Split(line, " ")

	kol, err := strconv.Atoi(parts[3])
	if err != nil {
		return "", 0, err
	}

	return parts[0], kol, nil
}

func parseLog(line string) (string, string, error) {
	parts := strings.SplitN(line, " ", 2)
	return parts[0], parts[1], nil
}
