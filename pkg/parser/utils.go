package parser

import pg_query "github.com/pganalyze/pg_query_go/v6"

func concatStringNodes(nodes []*pg_query.Node, separator string) string {
	var result string
	for _, node := range nodes {
		if node.GetString_().Sval != "" {
			result += node.GetString_().Sval
			result += separator
		}
	}
	return result[:len(result)-len(separator)]
}

func absoluteRangeToLineLocations(content string, start int, end int) (int, int, int, int) {
	lineStart := -1
	posStart := -1
	lineEnd := -1
	currentLine := 0
	currentLinePos := 0
	for i, rn := range content {
		if i == start {
			lineStart = currentLine
			posStart = currentLinePos
		}
		if i == end {
			lineEnd = currentLine
			return lineStart, posStart, lineEnd, currentLinePos
		}
		if rn == '\n' {
			currentLine += 1
			currentLinePos = 0
		} else {
			currentLinePos += 1
		}
	}
	return -1, -1, -1, -1
}
