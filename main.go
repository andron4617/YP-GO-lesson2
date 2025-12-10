package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func main() {
	// ожидаем один аргумент: путь до файла
	if len(os.Args) != 2 {
		// если аргументов нет или слишком много — считаем это ошибкой использования
		fmt.Fprintln(os.Stderr, "usage: yamlvalid <path-to-yaml>")
		os.Exit(1)
	}

	filePath := os.Args[1]

	// читаем содержимое файла
	data, err := os.ReadFile(filePath)
	if err != nil {
		// ошибка чтения файла: выводим в stderr и выходим с кодом 1
		fmt.Fprintf(os.Stderr, "%s: %v\n", filePath, err)
		os.Exit(1)
	}

	// разбираем YAML в дерево из yaml.Node
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		// ошибка парсинга YAML
		fmt.Fprintf(os.Stderr, "%s: %v\n", filePath, err)
		os.Exit(1)
	}

	// на этом шаге мы только убеждаемся, что файл читается и парсится.
	// Валидацию будем добавлять на следующих шагах.

	// успешное завершение
	os.Exit(0)
}
