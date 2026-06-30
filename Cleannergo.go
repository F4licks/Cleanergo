package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func getConfigPath() string {
	exePath, err := os.Executable()
	if err != nil {
		return filepath.Join("config_scripts", "config_cleanner.json")
	}
	exePath, _ = filepath.EvalSymlinks(exePath)
	exeDir := filepath.Dir(exePath)

	tmpDirs := []string{"go-build", "exe", "tmp", "temp"}
	baseDir := filepath.Base(exeDir)
	for _, d := range tmpDirs {
		if baseDir == d || len(baseDir) > 8 && baseDir[:8] == "go-build" {
			return filepath.Join("config_scripts", "config_cleanner.json")
		}
	}

	return filepath.Join(exeDir, "config_scripts", "config_cleanner.json")
}

func main() {
	configPath := getConfigPath()

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		fmt.Printf("Конфиг не найден: %s\n", configPath)
		return
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		fmt.Printf("Ошибка чтения: %v\n", err)
		return
	}

	var config struct {
		Targets map[string]string `json:"targets"`
	}

	if err := json.Unmarshal(data, &config); err != nil {
		fmt.Println("Ошибка Json")
		return
	}

	for label, pathStr := range config.Targets {
		path := filepath.Clean(pathStr)
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			fmt.Printf("%s: путь не найден (%s)\n", label, pathStr)
			continue
		}

		fmt.Printf("🧹 %s\n", label)

		entries, err := os.ReadDir(path)
		if err != nil {
			fmt.Printf("Ошибка чтения директории %s: %v\n", pathStr, err)
			continue
		}

		for _, entry := range entries {
			itemPath := filepath.Join(path, entry.Name())

			var removeErr error
			if entry.IsDir() {
				removeErr = os.RemoveAll(itemPath)
			} else {
				removeErr = os.Remove(itemPath)
			}

			if removeErr != nil {
				fmt.Printf("Пропущено: %s (%v)\n", itemPath, removeErr)
			}
		}
	}

	fmt.Println("Clean Done")
}
