package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

const version = "2.0.0" // current version

type langStat struct {
	name string
	size int64
}

func main() {
	// remove the duplicated program path
	if len(os.Args) > 1 && filepath.Base(os.Args[1]) == filepath.Base(os.Args[0]) {
		os.Args = append(os.Args[:1], os.Args[2:]...)
	}

	args := os.Args[1:] // get the args

	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, gray+"FlagError: unaccepted flag! Use --help"+reset)
		os.Exit(1)
	}

	input := args[0] // current input from command line
	sizeUnit := ""   // units for result

	if len(args) > 1 {
		sizeUnit = args[1] // second argument is unit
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
		fmt.Fprintln(os.Stderr, gray+"FlagError: unaccepted flag! Use --help"+reset)
		os.Exit(1)
	}
}

func runAll(unit string) {

	if unit != "" && unit != "-kb" && unit != "-mb" {
		fmt.Fprintln(os.Stderr, gray+"FlagError: unaccepted unit! Use --help"+reset)
		os.Exit(1)
	}

	stats := getStats(".") // root directory
	printSizes(stats, unit)
	printPercents(stats)
}

func getStats(root string) []langStat {
	var stats []langStat
	index := map[string]int{}

	// scan the all folders and file
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {

		if err != nil {
			fmt.Fprintln(os.Stderr, gray+"Could not read "+path+reset)

			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}

		// skip the development folders
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return fs.SkipDir
			}
		}

		// check d is file or not
		if !d.Type().IsRegular() {
			return nil
		}

		// get the language by its extention
		lang, ok := langs[filepath.Ext(path)]
		if !ok {
			return nil
		}

		// get a file info
		info, err := d.Info()
		if err != nil {
			fmt.Fprintln(os.Stderr, gray+"Could not read "+path+reset)
			return nil
		}

		i, seen := index[lang]
		if !seen {
			// create a new entry
			stats = append(stats, langStat{name: lang})
			i = len(stats) - 1
			index[lang] = i
		}

		// add this file's size to its language entry
		stats[i].size += info.Size()
		return nil
	})

	return stats
}

// format the file size
func formatSize(bytes int64, unit string) string {
	switch unit {
	case "-kb":
		return fmt.Sprintf("%.2f kb", float64(bytes)/1024)

	case "-mb":
		return fmt.Sprintf("%.2f mb", float64(bytes)/1048576)

	default:
		return fmt.Sprintf("%d byte", bytes)
	}
}

func printSizes(stats []langStat, unit string) {
	var total int64 // store the total size

	// get the file name and size
	for _, s := range stats {
		total += s.size // add the all sizes
		fmt.Printf("%s%s: [ %s ]%s\n", brightCyan, s.name, formatSize(s.size, unit), reset)
	}

	fmt.Printf("%sTotal: [ %s ]%s\n", brightYellow, formatSize(total, unit), reset)
}

func printPercents(stats []langStat) {
	var total int64 // store the total size

	for _, s := range stats {
		total += s.size // add the all sizes
	}

	if total == 0 {
		return
	}

	for _, s := range stats {
		// get the percents for each language
		p := float64(s.size) / float64(total) * 100
		fmt.Printf("%s%s: [ %.2f%% ]%s\n", brightGreen, s.name, p, reset)
	}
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
func updatePkg(pkg string) {
	fmt.Println("Updating...")

	// run the npm command
	out, err := exec.Command("npm", "install", "-g", pkg).CombinedOutput()

	if err != nil {
		fmt.Fprintln(os.Stderr, gray+"Update failed:"+reset, err)
		os.Exit(1)
	}

	fmt.Println(string(out))
	fmt.Println("Successfully updated! Please restart the tool.")
	fmt.Println("-------------------------------")
}
