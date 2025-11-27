package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows/registry"
)

func main() {
	// Отримуємо шлях до поточних шпалер з реєстру
	key, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\Desktop`, registry.QUERY_VALUE)
	if err != nil {
		fmt.Printf("Помилка відкриття реєстру: %v\n", err)
		os.Exit(1)
	}
	defer key.Close()

	wallpaperPath, _, err := key.GetStringValue("WallPaper")
	if err != nil {
		fmt.Printf("Помилка читання шляху шпалер: %v\n", err)
		os.Exit(1)
	}

	if wallpaperPath == "" {
		fmt.Println("Шпалери не встановлено")
		os.Exit(1)
	}

	fmt.Printf("Знайдено шпалери: %s\n", wallpaperPath)

	// Отримуємо директорію де знаходиться exe файл
	exePath, err := os.Executable()
	if err != nil {
		fmt.Printf("Помилка отримання шляху програми: %v\n", err)
		os.Exit(1)
	}
	exeDir := filepath.Dir(exePath)

	// Створюємо папку wallpapers
	wallpapersDir := filepath.Join(exeDir, "wallpapers")
	if err := os.MkdirAll(wallpapersDir, 0755); err != nil {
		fmt.Printf("Помилка створення папки: %v\n", err)
		os.Exit(1)
	}

	// Генеруємо ім'я файлу з датою та часом
	ext := filepath.Ext(wallpaperPath)
	if ext == "" {
		ext = ".jpg"
	}
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	newFileName := fmt.Sprintf("wallpaper_%s%s", timestamp, ext)
	destPath := filepath.Join(wallpapersDir, newFileName)

	// Копіюємо файл
	if err := copyFile(wallpaperPath, destPath); err != nil {
		fmt.Printf("Помилка копіювання: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Шпалери збережено: %s\n", destPath)

	fmt.Println("\nЗакриття через 5 секунд...")
	time.Sleep(5 * time.Second)
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}
