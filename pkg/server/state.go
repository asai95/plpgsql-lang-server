package server

import (
	"github.com/asai95/plpgsql-lang-server/pkg/parser"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

type ServerState struct {
	Name    string
	Version string
	Parser  *parser.Parser
	Files   map[protocol.DocumentUri]string
}

func NewServerState(name string, version string) *ServerState {
	return &ServerState{
		Name:    name,
		Version: version,
		Parser:  nil,
		Files:   make(map[protocol.DocumentUri]string),
	}
}
