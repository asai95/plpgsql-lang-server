package server

import (
	"strings"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func createOnDocumentSaveMethod(state *ServerState) func(context *glsp.Context, params *protocol.DidSaveTextDocumentParams) error {
	return func(context *glsp.Context, params *protocol.DidSaveTextDocumentParams) error {
		strippedURI := strings.TrimPrefix(string(params.TextDocument.URI), "file://")
		err := state.Parser.ParseFile(strippedURI)
		if err != nil {
			return err
		}
		state.Files[params.TextDocument.URI] = *params.Text
		return nil
	}
}

func createOnDocumentOpenMethod(state *ServerState) func(context *glsp.Context, params *protocol.DidOpenTextDocumentParams) error {
	return func(context *glsp.Context, params *protocol.DidOpenTextDocumentParams) error {
		state.Files[params.TextDocument.URI] = params.TextDocument.Text
		return nil
	}
}
