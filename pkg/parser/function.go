package parser

import (
	"strings"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

type TypedArgument struct {
	Name string
	Type string
}

type FileLocation struct {
	FileName  string
	LineStart int
	PosStart  int
	LineEnd   int
	PosEnd    int
}

type FunctionDefinition struct {
	Name       string
	Arguments  []*TypedArgument
	ReturnType string
	Locations  []*FileLocation
}

func NewFunctionDefinition(stmt *pg_query.RawStmt, filename string, content string) *FunctionDefinition {
	funcStmt := stmt.GetStmt().GetCreateFunctionStmt()
	if funcStmt == nil {
		return nil
	}
	name := concatStringNodes(funcStmt.Funcname, ".")
	args := exctractFunctionArguments(funcStmt.GetParameters())
	returnType := concatStringNodes(funcStmt.ReturnType.GetNames(), ".")

	def := FunctionDefinition{
		Name:       name,
		Arguments:  args,
		ReturnType: returnType,
		Locations:  make([]*FileLocation, 0),
	}
	stmtStart := stmt.GetStmtLocation()
	stmtEnd := stmtStart + stmt.GetStmtLen()
	stmtStr := content[stmtStart:stmtEnd]

	nameStart := strings.Index(stmtStr, name) + int(stmtStart)
	nameEnd := nameStart + len(name)
	lineStart, posStart, lineEnd, posEnd := absoluteRangeToLineLocations(content, nameStart, nameEnd)
	if lineStart > -1 && lineEnd > -1 {
		def.Locations = append(def.Locations, &FileLocation{
			FileName:  filename,
			LineStart: lineStart,
			PosStart:  posStart,
			LineEnd:   lineEnd,
			PosEnd:    posEnd,
		})
	}

	return &def
}

func exctractFunctionArguments(nodes []*pg_query.Node) []*TypedArgument {
	result := []*TypedArgument{}
	for _, node := range nodes {
		fnParamNode := node.GetFunctionParameter()
		if fnParamNode != nil && fnParamNode.GetArgType() != nil {
			argName := fnParamNode.GetName()
			argType := concatStringNodes(fnParamNode.GetArgType().GetNames(), ".")
			result = append(result, &TypedArgument{
				Name: argName,
				Type: argType,
			})
		}
	}
	return result
}
