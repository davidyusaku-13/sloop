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
  list                       show all users and their roles
  add <name> [-role viewer]  create a user (asks for a password); the role is
                             viewer (watch only) unless you give -role admin
  role <name> <role>         change a user's role: admin or viewer
  passwd <name>              change a password and sign that user out everywhere
  remove <name>              delete a user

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
		for _, u := range store.Users() {
			fmt.Printf("%-32s %s\n", u.Name, u.Role)
		}
		return 0
	case cmd == "add" && fs.NArg() >= 2:
		role, err := roleFlag(fs.Args()[2:])
		if err != nil {
			return fail(err)
		}
		if err := auth.ValidateName(name); err != nil {
			return fail(err)
		}
		password, err := readNewPassword()
		if err != nil {
			return fail(err)
		}
		if err := store.Add(name, password, role); err != nil {
			return fail(err)
		}
		fmt.Fprintf(os.Stderr, "Created %s %s\n", role, name)
		return 0
	case cmd == "role" && fs.NArg() == 3:
		if err := store.SetRole(name, fs.Arg(2)); err != nil {
			return fail(err)
		}
		fmt.Fprintf(os.Stderr, "%s is now %s\n", name, fs.Arg(2))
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

// roleFlag parses the flags after "add <name>".
func roleFlag(args []string) (string, error) {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	role := fs.String("role", auth.RoleViewer, "admin or viewer")
	if err := fs.Parse(args); err != nil {
		return "", err
	}
	if fs.NArg() > 0 {
		return "", fmt.Errorf("unexpected %q", fs.Arg(0))
	}
	return *role, auth.ValidateRole(*role)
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
