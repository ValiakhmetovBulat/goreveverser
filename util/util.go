package util

import (
	"fmt"
	"strings"

	"github.com/goretk/gore"
)

// вывод разделителя для лучшей читаемости
func printDivider() string {
	return "------------------------------------------------\n"
}

// получение типов рекурсивно
func getFieldsRecursive(t gore.GoType, level int) string {
	var builder strings.Builder

	indent := strings.Repeat("  ", level)

	if level == 0 {
		builder.WriteString(fmt.Sprintf("Тип: %s\n", t.Name))
	}

	for i, f := range t.Fields {
		// f.FieldName - наименование структуры поля, если оно таковым является
		// f.Name - наименование типа данных
		builder.WriteString(fmt.Sprintf("%s%d) %s ||| %s", indent, i, f.FieldName, f.Name))

		if f.FieldName != "" && len(f.Fields) > 0 {
			builder.WriteString(" {\n")
			builder.WriteString(getFieldsRecursive(*f, level+1))
			builder.WriteString(fmt.Sprintf("%s}", indent))
		}

		builder.WriteString("\n")
	}

	return builder.String()
}

// GetFieldsRecursive обертка для рекурсивного получения типов
func GetFieldsRecursive(t gore.GoType) string {
	return getFieldsRecursive(t, 0)
}

func GetTypes(f *gore.GoFile) (string, error) {
	var builder strings.Builder

	types, err := f.GetTypes()

	if err != nil {
		return "", err
	}

	for i, t := range types {

		builder.WriteString(fmt.Sprintf("%d. %s ||| %s\n", i, t.FieldName, t.Name))
		builder.WriteString(GetFieldsRecursive(*t))

		builder.WriteString(printDivider())
	}

	return builder.String(), nil
}

func GetPackages(f *gore.GoFile) (string, error) {
	var builder strings.Builder

	pkgs, err := f.GetPackages()
	if err != nil {
		return builder.String(), err
	}

	for i, pkg := range pkgs {
		builder.WriteString(printDivider())

		builder.WriteString(fmt.Sprintf("%d. PACKAGE NAME: %s\n", i, pkg.Name))
		builder.WriteString(fmt.Sprintf("PACKAGE FILEPATH: %s\n", pkg.Filepath))
		builder.WriteString(fmt.Sprintf("PACKAGE FUNCTIONS:\n"))

		for j, fn := range pkg.Functions {
			builder.WriteString(fmt.Sprintf("%d) %s\n", j, fn.Name))
		}

		builder.WriteString(fmt.Sprintf("PACKAGE METHODS:\n"))

		for k, md := range pkg.Methods {
			builder.WriteString(fmt.Sprintf("%d) %s\n", k, md.Name))

			builder.WriteString(fmt.Sprintf("%s\n", md.Receiver))
		}
	}

	return builder.String(), nil
}
