package server

import protocol "github.com/tliron/glsp/protocol_3_16"

func getServerCapabilities() protocol.ServerCapabilities {
	capabilities := protocol.ServerCapabilities{}
	capabilities.TextDocumentSync = protocol.TextDocumentSyncKindFull
	capabilities.DefinitionProvider = true
	return capabilities
}
