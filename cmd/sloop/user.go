package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"golang.org/x/term"

	"github.com/davidyusaku-13/sloop/internal/auth"
	"github.com/davidyusaku-13/sloop/internal/config"
)

const userUsage = `Usage: sloop user [-config sloop.yml] <command> [name]

Commands:
  list            show all users
  add <name>      create a user (asks for a password)
  passwd <name>   change a password and sign that user out everywhere
  remove <name>   delete a user

When stdin isn't a terminal, the password is read from its first line.
A running Sloop picks up changes within a few seconds.
`

// runUser implements "sloop user".
func runUser(args []string) int {
	fs := flag.NewFlagSet("user", flag.ExitOnError)
	configPath := fs.String("config", "sloop.yml", "path to the config file")
	fs.Usage = func() { fmt.Fprint(os.Stderr, userUsage) }
	fs.Parse(args)
	cmd, name := fs.Arg(0), fs.Arg(1)

	store, err := auth.Open(usersFile(*configPath))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	switch {
	case cmd == "list" && fs.NArg() == 1:
		for _, n := range store.Names() {
			fmt.Println(n)
		}
		return 0
	case cmd == "add" && fs.NArg() == 2:
		if err := auth.ValidateName(name); err != nil {
			return fail(err)
		}
		password, err := readNewPassword()
		if err != nil {
			return fail(err)
		}
		if err := store.Add(name, password); err != nil {
			return fail(err)
		}
		fmt.Fprintf(os.Stderr, "Created user %s\n", name)
		return 0
	case cmd == "passwd" && fs.NArg() == 2:
		if !slices.Contains(store.Names(), name) {
			return fail(auth.ErrUserNotFound)
		}
		password, err := readNewPassword()
		if err != nil {
			return fail(err)
		}
		if err := store.SetPassword(name, password); err != nil {
			return fail(err)
		}
		fmt.Fprintf(os.Stderr, "Changed the password for %s\n", name)
		return 0
	case cmd == "remove" && fs.NArg() == 2:
		if err := store.Remove(name); err != nil {
			return fail(err)
		}
		fmt.Fprintf(os.Stderr, "Removed user %s\n", name)
		if store.Len() == 0 {
			fmt.Fprintln(os.Stderr, "No users left: Sloop will create a new admin user on its next start.")
		}
		return 0
	}
	fs.Usage()
	return 2
}

// usersFile returns the users file named in the config, or the default when
// there's no config yet.
func usersFile(configPath string) string {
	if cfg, err := config.Load(configPath); err == nil {
		return cfg.Auth.UsersFile
	}
	return "sloop-users.json"
}

func readNewPassword() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", errors.New("no password on stdin")
		}
		password := strings.TrimRight(line, "\r\n")
		return password, auth.ValidatePassword(password)
	}
	fmt.Fprint(os.Stderr, "New password: ")
	first, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	if err := auth.ValidatePassword(string(first)); err != nil {
		return "", err
	}
	fmt.Fprint(os.Stderr, "Repeat it: ")
	second, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	if string(first) != string(second) {
		return "", errors.New("the passwords don't match")
	}
	return string(first), nil
}

func fail(err error) int {
	fmt.Fprintln(os.Stderr, err)
	return 1
}
