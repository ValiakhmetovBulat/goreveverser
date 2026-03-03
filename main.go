package main

import (
	"fmt"
	"gorev/util"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/alecthomas/kingpin/v2"
	"github.com/goretk/gore"
)

const (
	// корневая директория с бинарниками
	baseDirConst = "/home/rei/Desktop/tatlin/grpc"
	// директория для вывода файлов по умолчанию
	outputDirConst = "output"
	// доступные режимы
	packagesMode = "packages"
	typesMode    = "types"
	allMode      = "all"
)

// настройка флагов тулзы
var (
	outputFile = kingpin.Flag("outfile", "Output file").Short('o').String()
	outputDir  = kingpin.Flag("dir", "Output directory").Short('d').Default(outputDirConst).String()
	baseDir    = kingpin.Flag("basedir", "Base binary directory").Short('b').Required().Default(baseDirConst).String()
	verbose    = kingpin.Flag("verbose", "Verbose mode").Short('v').Default("false").Bool()
)

// наименование бинарных файлов
var paths = []string{"_usr_bin_cyp_dac", "_usr_bin_cyp-rbac", "_usr_bin_tb_cp_gRPC_server"}

// режимы работы
var modes = []string{packagesMode, typesMode, allMode}

// функция для чтения опции из ввода пользователя
func readOption() (int, error) {
	var input string

	fmt.Print("enter option: ")

	_, err := fmt.Scanln(&input)

	if err != nil {
		fmt.Printf("error reading input: %v", err)
		return -1, err
	}

	result, err := strconv.Atoi(input)

	if err != nil {
		fmt.Printf("error converting input to int: %v", err)
		return -1, err
	}

	return result, nil
}

func main() {
	// настраиваем флаги
	kingpin.CommandLine.HelpFlag.Short('h')
	kingpin.Parse()

	// выводим доступные бинарники (берется из переменной paths)
	for i, path := range paths {
		fmt.Println(strconv.Itoa(i) + ") " + path)
	}

	// читаем инпут пользователя (выбор бинарника)
	selectedPath, err := readOption()

	if err != nil {
		return
	}

	// открываем бинарник в gore (базовая директория + выбранный бинарник)
	f, err := gore.Open(filepath.Join(*baseDir, paths[selectedPath]))
	if err != nil {
		fmt.Printf("error opening file: %v", err)
		return
	}

	defer func() {
		if err := f.Close(); err != nil {
			log.Printf("error closing file with gore: %v", err)
		}
	}()

	// выводим доступные режимы (0 - пакеты, 1 - типы, 2 - все)
	for j, mode := range modes {
		fmt.Println(strconv.Itoa(j) + ") " + mode)
	}

	// читаем инпут пользователя (выбор режима)
	selectedMode, err := readOption()

	if err != nil {
		return
	}

	// результирующая переменная
	var result string

	// в зависимости от режима делаем реверс
	switch modes[selectedMode] {
	// если пакеты
	case packagesMode:
		result, err = util.GetPackages(f)

		if err != nil {
			fmt.Printf("error getting packages: %v\n", err)
			return
		}
		// если типы
	case typesMode:
		result, err = util.GetTypes(f)

		if err != nil {
			fmt.Printf("error getting types: %v\n", err)
			return
		}
	case allMode:
		result, err = util.GetPackages(f)

		if err != nil {
			fmt.Printf("error getting packages: %v\n", err)
			return
		}

		typesResult, err := util.GetTypes(f)

		if err != nil {
			fmt.Printf("error getting types: %v\n", err)
			return
		}

		result = strings.Join([]string{result, typesResult}, "\n")
	}

	// выводим в консоль если флаг verbose установлен
	if *verbose {
		fmt.Println(result)
	}

	// если параметр outfile не пуст, то выводим в него полученные данные
	if *outputFile != "" {
		err = os.WriteFile(filepath.Join(*outputDir, *outputFile), []byte(result), 0644)
		if err != nil {
			fmt.Printf("error writing file: %v\n", err)
			return
		}
	}
}
