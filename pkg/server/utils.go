package server

import (
	"github.com/asai95/plpgsql-lang-server/pkg/parser"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func parseLocToProtocolLoc(loc *parser.FileLocation) *protocol.Location {
	uri := protocol.DocumentUri("file://" + loc.FileName)
	return &protocol.Location{
		URI: uri,
		Range: protocol.Range{
			Start: protocol.Position{
				Line:      protocol.UInteger(loc.LineStart),
				Character: protocol.UInteger(loc.PosStart),
			},
			End: protocol.Position{
				Line:      protocol.UInteger(loc.LineEnd),
				Character: protocol.UInteger(loc.PosEnd),
			},
		},
	}
}
