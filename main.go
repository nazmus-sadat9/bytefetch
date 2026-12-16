package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const version = "1.3.0" // current version

func main() {
	// remove the duplicated program path
	if len(os.Args) > 1 && filepath.Base(os.Args[1]) == filepath.Base(os.Args[0]) {
		os.Args = append(os.Args[:1], os.Args[2:]...)
	}

	args := os.Args[1:] // get the args

	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, gray + "FlagError: unaccepted flag! Use --help" + reset)
		os.Exit(1)
	}

	input := args[0]  // current input from command line
	sizeUnit := ""    // units for result

	if len(args) > 1 {
		sizeUnit = args[1]
	}

	switch input {
	case "-r", "--run":
		runAll(sizeUnit)

	case "-v", "--version":
		fmt.Println(bold + "v" + version + reset)

	case "-h", "--help":
		printHelp()

	case "-u", "--update":
		updatePkg("bytefetch")

	default:
		fmt.Fprintln(os.Stderr, gray + "FlagError: unaccepted flag! Use --help" + reset)
		os.Exit(1)
	}
}

func runAll(size string)  {
	fmt.Println(size)
}

// prints the all help commands
func printHelp() {
	fmt.Println(`
Usage:
  bytefetch -r <unit>

Flags:
  -r, --run        run the tool
  -v, --version    show the current version
  -u, --update     update the package
  -h, --help       show the help

Units:
  -kb              size shows in kilobytes
  -mb              size shows in megabytes`)
}

// update the package by npm
func updatePkg(pkg string)  {
	fmt.Println("Updating...")
	
	// run the npm command
	out, err := exec.Command("npm", "install", "-g", pkg).CombinedOutput()

	if err != nil {
		fmt.Fprintln(os.Stderr, "Update failed:", err)
		os.Exit(1)
	}

	fmt.Println(string(out))
	fmt.Println("Successfully updated! Please restart the tool.")
	fmt.Println("-------------------------------")
}
