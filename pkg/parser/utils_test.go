package parser

import (
	"testing"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

func TestConcatStringNodes(t *testing.T) {
	createStringNodes := func(sl []string) []*pg_query.Node {
		result := make([]*pg_query.Node, len(sl))
		for i, s := range sl {
			result[i] = pg_query.MakeStrNode(s)
		}
		return result
	}

	t.Run("Happy", func(t *testing.T) {
		want := "abra-kadabra"
		nodes := createStringNodes([]string{"abra", "kadabra"})
		result := concatStringNodes(nodes, "-")
		if result != want {
			t.Fatalf("Expected %s, got %s", want, result)
		}
	})

	t.Run("Single", func(t *testing.T) {
		want := "abra"
		nodes := createStringNodes([]string{"abra"})
		result := concatStringNodes(nodes, "-")
		if result != want {
			t.Fatalf("Expected %s, got %s", want, result)
		}
	})

	t.Run("Invalid Node", func(t *testing.T) {
		want := "abra"
		nodes := createStringNodes([]string{"abra"})
		nodes = append(nodes, pg_query.MakeIntNode(1))
		result := concatStringNodes(nodes, "-")
		if result != want {
			t.Fatalf("Expected %s, got %s", want, result)
		}
	})

	t.Run("Empty", func(t *testing.T) {
		want := ""
		nodes := createStringNodes([]string{})
		result := concatStringNodes(nodes, "-")
		if result != want {
			t.Fatalf("Expected %s, got %s", want, result)
		}
	})
}

func TestAbsoluteRangeToLineLocations(t *testing.T) {
	t.Run("Happy", func(t *testing.T) {
		content := "line 1\nline 2\nline 3\nline4\n"
		want := LinePos{
			LineStart: 1,
			PosStart:  2,
			LineEnd:   3,
			PosEnd:    4,
		}
		result := absoluteRangeToLineLocations(content, 9, 25)
		if *result != want {
			t.Fatalf("Expected %v, got %v", want, *result)
		}
	})

	t.Run("Left Out Of Bound", func(t *testing.T) {
		content := "line 1\nline 2\nline 3\nline4\n"
		var want *LinePos = nil
		result := absoluteRangeToLineLocations(content, -1, 25)
		if result != want {
			t.Fatalf("Expected %v, got %v", want, *result)
		}
	})

	t.Run("Right Out Of Bound", func(t *testing.T) {
		content := "line 1\nline 2\nline 3\nline4\n"
		var want *LinePos = nil
		result := absoluteRangeToLineLocations(content, 0, 32)
		if result != want {
			t.Fatalf("Expected %v, got %v", want, *result)
		}
	})

	t.Run("Only Empty Lines", func(t *testing.T) {
		content := "\n\n\n\n"
		want := LinePos{
			LineStart: 0,
			PosStart:  0,
			LineEnd:   2,
			PosEnd:    0,
		}
		result := absoluteRangeToLineLocations(content, 0, 2)
		if *result != want {
			t.Fatalf("Expected %v, got %v", want, *result)
		}
	})
}
