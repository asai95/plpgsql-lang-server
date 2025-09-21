package server

import (
	"strings"
	"unicode"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func createGotoDefinitionMethod(state *ServerState) func(context *glsp.Context, params *protocol.DefinitionParams) (any, error) {
	return func(context *glsp.Context, params *protocol.DefinitionParams) (any, error) {
		file, ok := state.Files[params.TextDocument.URI]
		if !ok {
			return nil, nil
		}
		pos := params.Position

		lines := strings.Split(file, "\n")
		if int(pos.Line) > len(lines) {
			log.Errorf("invalid position: %v", pos)
			return nil, nil
		}

		line := lines[pos.Line]

		start := int(pos.Character)
		end := int(pos.Character)

		for start > 0 {
			r := rune(line[start-1])
			if isTerminal(r) {
				break
			}
			start--
		}

		for end < len(line) {
			r := rune(line[end])
			if isTerminal(r) {
				break
			}
			end++
		}

		if start == end {
			return nil, nil
		}

		word := line[start:end]

		fn, ok := state.Parser.Functions[word]
		if !ok {
			return nil, nil
		}

		if len(fn.Locations) == 0 {
			return nil, nil
		}

		response := make([]*protocol.Location, 0)

		for _, loc := range fn.Locations {
			protocolLoc := parseLocToProtocolLoc(loc)
			response = append(response, protocolLoc)
		}
		return response, nil
	}
}

var terminal = map[rune]bool{
	'\'': true,
	'"':  true,
	'(':  true,
	')':  true,
	'[':  true,
	']':  true,
	'{':  true,
	'}':  true,
	';':  true,
}

func isTerminal(r rune) bool {
	if isSpace(r) {
		return true
	}

	return terminal[r]
}

func isSpace(r rune) bool {
	return unicode.IsSpace(r) || r == ','
}
