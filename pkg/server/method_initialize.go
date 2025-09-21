package server

import (
	"strings"

	"github.com/asai95/plpgsql-lang-server/pkg/parser"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func createInitializeMethod(state *ServerState) func(context *glsp.Context, params *protocol.InitializeParams) (any, error) {
	return func(context *glsp.Context, params *protocol.InitializeParams) (any, error) {
		capabilities := getServerCapabilities()
		paths := make([]string, 0)
		optionsMap, ok := params.InitializationOptions.(map[string]interface{})
		if ok {
			s, ok := optionsMap["paths"].(string)
			if ok {
				for _, p := range strings.Split(s, ",") {
					if params.RootPath != nil {
						paths = append(paths, *params.RootPath+p)
					}
				}
			}
		}

		state.Parser = parser.NewParser(paths)
		state.Parser.ParseAll()

		return protocol.InitializeResult{
			Capabilities: capabilities,
			ServerInfo: &protocol.InitializeResultServerInfo{
				Name:    state.Name,
				Version: &state.Version,
			},
		}, nil
	}
}
