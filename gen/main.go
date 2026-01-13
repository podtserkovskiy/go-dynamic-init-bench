package main

import (
	"fmt"
	"os"
)

func main() {
	// const N = 10
	const N = 500_000
	os.Mkdir("out", 0755)
	generateGoFileWithFunctions("out/functions.go", N)
	generateGoFileWithVariables("out/variables.go", N)
	generateGoFileWithStaticVariables("out/static-variables.go", N)
	generateGoFileWithOptimisedVariables("out/opt-variables.go", N)
	fmt.Println("Go files generated successfully.")
}

func generateGoFileWithFunctions(filePath string, n int) error {
	file, _ := os.Create(filePath)
	defer file.Close()

	file.WriteString("package foo\n\n")

	file.WriteString("import \"fmt\"\n\n")

	for i := 1; i <= n; i++ {
		functionCode := fmt.Sprintf("func Function%d() string {\n\treturn fmt.Sprint(`hello`)\n}\n\n", i)
		file.WriteString(functionCode)
	}

	return nil
}

func generateGoFileWithVariables(filePath string, n int) error {
	file, _ := os.Create(filePath)
	defer file.Close()

	file.WriteString("package foo\n\n")

	file.WriteString("import \"fmt\"\n\n")

	for i := 1; i <= n; i++ {
		variableCode := fmt.Sprintf("var Variable%d = fmt.Sprint(`hello`)\n", i)
		file.WriteString(variableCode)
	}

	return nil
}

func generateGoFileWithStaticVariables(filePath string, n int) error {
	file, _ := os.Create(filePath)
	defer file.Close()

	file.WriteString("package foo\n\n")

	for i := 1; i <= n; i++ {
		variableCode := fmt.Sprintf("var SVariable%d = `hello`\n", i)
		file.WriteString(variableCode)
	}

	return nil
}

func generateGoFileWithOptimisedVariables(filePath string, n int) error {
	file, _ := os.Create(filePath)
	defer file.Close()

	file.WriteString("package foo\n\n")

	file.WriteString("import \"fmt\"\n\n")

	for i := 1; i <= n; i++ {
		variableCode := fmt.Sprintf("var OVariable%d string\n", i)
		file.WriteString(variableCode)
	}

	file.WriteString("\n")

	for i := 1; i <= n; i += 1000 {
		initFunctionCode := fmt.Sprintf("func init() {\n")
		for j := i; j < i+1000 && j <= n; j++ {
			initFunctionCode += fmt.Sprintf("\tOVariable%d = fmt.Sprint(`hello`)\n", j)
		}
		initFunctionCode += "}\n\n"
		file.WriteString(initFunctionCode)
	}

	return nil
}
