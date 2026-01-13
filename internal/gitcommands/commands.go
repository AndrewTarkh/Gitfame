package gitcommands

import (
	"os/exec"
	"strings"
)

func GitPath() (string, error) {
	gitPath, err := exec.LookPath("git")
	if err != nil {
		return "", err
	}

	return gitPath, nil
}

func runGit(repository string, args ...string) ([]string, error) {
	gitPath, err := GitPath()
	if err != nil {
		return nil, err
	}

	command := exec.Command(gitPath, args...)
	command.Dir = repository

	out, err := command.Output()
	if err != nil {
		return nil, err
	}

	splout := strings.Split(string(out), "\n")
	lines := make([]string, 0)

	for _, line := range splout {
		if line != "" {
			lines = append(lines, line)
		}
	}

	return lines, nil
}

func FindFiles(repository, revision string) ([]string, error) {
	return runGit(repository, "ls-tree", "-r", "--name-only", revision)
}

func Blame(file, repository, revision string) ([]string, error) {
	return runGit(repository, "blame", "--porcelain", revision, "--", file)
}

func Log(file, repository, revision string, useCommitter bool) ([]string, error) {
	formatArg := "--format=format:%H %an"
	if useCommitter {
		formatArg = "--format=format:%H %cn"
	}

	return runGit(repository, "log", formatArg, revision, "--", file)
}
