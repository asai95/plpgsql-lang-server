package parser

import pg_query "github.com/pganalyze/pg_query_go/v6"

func concatStringNodes(nodes []*pg_query.Node, separator string) string {
	var result string
	for _, node := range nodes {
		if node != nil && node.GetString_() != nil && node.GetString_().Sval != "" {
			result += node.GetString_().Sval
			result += separator
		}
	}
	if len(result) == 0 {
		return result
	}
	return result[:len(result)-len(separator)]
}

func absoluteRangeToLineLocations(content string, start int, end int) *LinePos {
	lineStart := 0
	posStart := 0
	currentLine := 0
	currentLinePos := 0
	if start < 0 || end < 0 || end < start {
		return nil
	}
	for i, rn := range content {
		if i == start {
			lineStart = currentLine
			posStart = currentLinePos
		}
		if i == end {
			return &LinePos{
				LineStart: lineStart,
				PosStart:  posStart,
				LineEnd:   currentLine,
				PosEnd:    currentLinePos,
			}
		}
		if rn == '\n' {
			currentLine += 1
			currentLinePos = 0
		} else {
			currentLinePos += 1
		}
	}
	return nil
}
