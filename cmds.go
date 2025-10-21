package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const Version = "0.1.0"

func Run() {
	baseDir, binDir, err := initDirs()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error initializing directories:", err)
		os.Exit(1)
	}
	_ = baseDir
	_ = binDir

	if len(os.Args) < 2 {
		printUsage()
		return
	}

	cmd := os.Args[1]
	switch cmd {
	case "install":
		handleInstall(os.Args[2:])
	case "list":
		handleList(os.Args[2:])
	case "remove":
		handleRemove(os.Args[2:])
	case "version":
		fmt.Println("RaftPkg version:", Version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Println("Unknown command:", cmd)
		printUsage()
	}
}

func printUsage() {
	fmt.Println(`Usage:
  raftpkg <command> [options]

Commands:
  install <pkg> [--url <url>]  Install a package
  remove <pkg>                 Remove a package
  list                         List installed packages
  version                      Show version
  help                         Show this help`)
}

func handleInstall(args []string) {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	url := fs.String("url", "", "Direct download URL of the binary (optional)")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Println("Usage: raftpkg install <pkg> [--url <url>]")
		return
	}

	pkgName := fs.Arg(0)
	fmt.Printf("Installing package: %s\n", pkgName)
	if *url == "" {
		fmt.Println("No URL provided. Example usage: raftpkg install mytool --url https://example.com/mytool.tar.gz")
		return
	}

	err := DownloadAndInstall(pkgName, *url)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Install failed:", err)
		os.Exit(1)
	}
	fmt.Println("✅ Installed successfully:", pkgName)
}

func handleList(args []string) {
	fmt.Println("Installed packages:")
	listInstalledPkgs()
}

func handleRemove(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: raftpkg remove <pkg>")
		return
	}
	pkgName := args[0]
	err := removePkg(pkgName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Remove failed:", err)
		os.Exit(1)
	}
	fmt.Println("Removed:", pkgName)
}

func initDirs() (baseDir, binDir string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}

	if runtime.GOOS == "windows" {
		local := os.Getenv("LOCALAPPDATA")
		if local == "" {
			local = filepath.Join(home, "AppData", "Local")
		}
		baseDir = filepath.Join(local, "RaftPkg")
	} else {
		baseDir = filepath.Join(home, ".raftpkg")
	}

	binDir = filepath.Join(baseDir, "bin")
	err = os.MkdirAll(binDir, 0755)
	return baseDir, binDir, err
}
