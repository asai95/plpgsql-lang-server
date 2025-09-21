package parser

import (
	"os"
	"path/filepath"
	"sync"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

func parseFile(filename string) ([]*FunctionDefinition, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	strContent := string(content)
	tree, err := pg_query.Parse(strContent)
	functions := []*FunctionDefinition{}
	if err != nil {
		return nil, err
	}
	for _, stmtNode := range tree.Stmts {
		if stmtNode.GetStmt().GetCreateFunctionStmt() != nil {
			funcDef := NewFunctionDefinition(stmtNode, filename, strContent)
			if funcDef != nil {
				functions = append(functions, funcDef)
			}
		}
	}
	return functions, nil
}

func readAndProcessFilesConcurrently(dirname string, functionsChan chan<- *FunctionDefinition) {
	files, err := filepath.Glob(dirname)
	if err != nil {
		panic(err)
	}

	var wg sync.WaitGroup
	for _, filename := range files {
		file, err := os.Stat(filename)
		if err != nil {
			continue
		}
		if file.IsDir() {
			continue
		}
		wg.Add(1)
		go func(filename string) {
			defer wg.Done()
			functions, err := parseFile(filename)
			if err != nil {
				return
			}
			for _, fn := range functions {
				functionsChan <- fn
			}

		}(filename)
	}
	wg.Wait()
}

func parseGlob(glob string) []*FunctionDefinition {
	functionsChan := make(chan *FunctionDefinition)
	functions := []*FunctionDefinition{}

	go func() {
		readAndProcessFilesConcurrently(glob, functionsChan)
		close(functionsChan)
	}()

	for fn := range functionsChan {
		functions = append(functions, fn)
	}

	return functions
}
