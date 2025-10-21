package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func DownloadAndInstall(pkgName, url string) error {
	if url == "" {
		return buildLocalPackage(pkgName)
	}
	return installFromURL(pkgName, url)
}

func buildLocalPackage(pkgName string) error {
	pkgPath := filepath.Join("packages", pkgName)
	if _, err := os.Stat(pkgPath); os.IsNotExist(err) {
		return fmt.Errorf("package '%s' not found in ./packages/", pkgName)
	}

	buildScript := filepath.Join(pkgPath, "build.sh")
	goFile := filepath.Join(pkgPath, pkgName+".go")
	outputBin := filepath.Join(getBinPath(), pkgName)
	os.MkdirAll(getBinPath(), 0755)

	if _, err := os.Stat(buildScript); err == nil {
		fmt.Println("→ Running build.sh for", pkgName)
		cmd := exec.Command("bash", buildScript)
		cmd.Dir = pkgPath
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("build.sh failed: %w", err)
		}
	} else if _, err := os.Stat(goFile); err == nil {
		fmt.Println("→ Building Go package:", pkgName)
		cmd := exec.Command("go", "build", "-o", outputBin, goFile)
		cmd.Dir = pkgPath
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("go build failed: %w", err)
		}
	} else {
		return fmt.Errorf("no build script or Go file found for '%s'", pkgName)
	}

	if runtime.GOOS != "windows" {
		os.Chmod(outputBin, 0755)
	}

	fmt.Println("→ Installed to:", outputBin)
	return recordInstalled(pkgName, outputBin)
}

func installFromURL(pkgName, url string) error {
	fmt.Println("→ Downloading from:", url)

	binPath := getBinPath()
	os.MkdirAll(binPath, 0755)
	targetFile := filepath.Join(binPath, pkgName)

	out, err := os.Create(targetFile)
	if err != nil {
		return err
	}
	defer out.Close()

	resp, err := exec.Command("curl", "-fsSL", url).Output()
	if err != nil {
		return fmt.Errorf("failed to fetch: %w", err)
	}
	out.Write(resp)

	if runtime.GOOS != "windows" {
		os.Chmod(targetFile, 0755)
	}

	fmt.Println("→ Installed to:", targetFile)
	return recordInstalled(pkgName, targetFile)
}

func recordInstalled(pkgName, path string) error {
	file := filepath.Join(getBasePath(), "installed.txt")
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(fmt.Sprintf("%s:%s\n", pkgName, path))
	return err
}

func listInstalledPkgs() {
	file := filepath.Join(getBasePath(), "installed.txt")
	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Println("No packages installed yet.")
		return
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fmt.Println(" -", line)
	}
}

func removePkg(pkgName string) error {
	file := filepath.Join(getBasePath(), "installed.txt")
	data, _ := os.ReadFile(file)
	lines := strings.Split(string(data), "\n")

	var newLines []string
	for _, line := range lines {
		if !strings.HasPrefix(line, pkgName+":") {
			newLines = append(newLines, line)
		} else {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				os.Remove(parts[1])
				fmt.Println("Deleted:", parts[1])
			}
		}
	}

	return os.WriteFile(file, []byte(strings.Join(newLines, "\n")), 0644)
}

func getBasePath() string {
	home, _ := os.UserHomeDir()
	if runtime.GOOS == "windows" {
		local := os.Getenv("LOCALAPPDATA")
		if local == "" {
			local = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(local, "RaftPkg")
	}
	return filepath.Join(home, ".raftpkg")
}

func getBinPath() string {
	return filepath.Join(getBasePath(), "bin")
}
