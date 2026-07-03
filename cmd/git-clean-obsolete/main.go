package main

import (
	"bufio"
	"fmt"
	"github.com/Mithweth/git-tools/internal/auth"
	"github.com/Mithweth/git-tools/internal/git"
	"github.com/spf13/pflag"
	"os"
	"strings"
)

var (
	version = "dev"
	commit  = "none"
	date    = "never"
)

func DeleteBranches(obsoleteBranches []string, assumeYes, quiet bool) error {
	repository, err := git.GetRepository()
	if err != nil {
		return err
	}
	authMethod, err := auth.GetAuth(repository)
	if err != nil {
		return err
	}
	_, current, err := git.GetCurrentBranch()
	if err != nil {
		return err
	}
	if len(obsoleteBranches) == 0 {
		obsoleteBranches, err = git.GetObsoleteBranches(authMethod)
		if err != nil {
			return err
		}
	}
	if !assumeYes {
		fmt.Printf("Found %d obsolete branches :\n\n", len(obsoleteBranches))
		for _, branch := range obsoleteBranches {
			fmt.Println(branch)
		}
		fmt.Print("\nDelete them ? [y/N] ")
		reader := bufio.NewReader(os.Stdin)
		text, _ := reader.ReadString('\n')
		text = strings.ToUpper(strings.TrimSpace(text))
		if text == "" || text[0] != 'Y' {
			return nil
		}
	}
	for _, branch := range obsoleteBranches {
		if branch == current {
			fmt.Printf("%q skipped\n", branch)
			continue
		}
		if err := git.DeleteBranch(branch); err != nil {
			return err
		}
		if !quiet {
			fmt.Printf("%q deleted\n", branch)
		}
	}
	return nil
}

func main() {
	var (
		yes   bool
		quiet bool
	)
	if len(os.Args) > 1 {
		if os.Args[1] == "version" {
			fmt.Printf("%s (%s, %s)\n", version, commit, date)
			os.Exit(0)
		}
	}
	pflag.BoolVarP(&yes, "yes", "y", false, "do not ask for confirmation")
	pflag.BoolVarP(&quiet, "quiet", "q", false, "do not print deleted branch list")
	pflag.Parse()

	err := DeleteBranches(pflag.Args(), yes, quiet)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}
