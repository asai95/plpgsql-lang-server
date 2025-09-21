package server

import (
	"github.com/tliron/commonlog"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
	"github.com/tliron/glsp/server"

	_ "github.com/tliron/commonlog/simple"
)

var log = commonlog.GetLogger("plpgsql-lang-server")

const lsName = "plpgsql"

var (
	version string = "0.0.1"
	handler protocol.Handler
)

func initialized(context *glsp.Context, params *protocol.InitializedParams) error {
	return nil
}

func shutdown(context *glsp.Context) error {
	protocol.SetTraceValue(protocol.TraceValueOff)
	return nil
}

func setTrace(context *glsp.Context, params *protocol.SetTraceParams) error {
	protocol.SetTraceValue(params.Value)
	return nil
}

func RunServer() {
	// This increases logging verbosity (optional)
	commonlog.Configure(2, nil)

	state := NewServerState(lsName, version)

	initialize := createInitializeMethod(state)
	onDocumentOpen := createOnDocumentOpenMethod(state)
	onDocumentSave := createOnDocumentSaveMethod(state)
	gotoDefinition := createGotoDefinitionMethod(state)

	handler = protocol.Handler{
		Initialize:  initialize,
		Initialized: initialized,
		Shutdown:    shutdown,
		SetTrace:    setTrace,

		TextDocumentDidOpen: onDocumentOpen,
		TextDocumentDidSave: onDocumentSave,

		TextDocumentDefinition: gotoDefinition,
	}

	server := server.NewServer(&handler, lsName, false)

	server.RunStdio()
}
