package parser

type Parser struct {
	Paths     []string
	Functions map[string]*FunctionDefinition
}

func NewParser(paths []string) *Parser {
	return &Parser{
		Paths:     paths,
		Functions: make(map[string]*FunctionDefinition),
	}
}

func (p *Parser) ParseFile(filename string) error {
	functions, err := parseFile(filename)
	if err != nil {
		return err
	}
	for _, fn := range functions {
		_, ok := p.Functions[fn.Name]
		if !ok {
			p.Functions[fn.Name] = fn
		} else {
			p.Functions[fn.Name].Locations = append(p.Functions[fn.Name].Locations, fn.Locations...)
		}
	}
	return nil
}

func (p *Parser) ParseAll() error {
	p.Functions = make(map[string]*FunctionDefinition)
	allFunctions := make([]*FunctionDefinition, 0)
	for _, path := range p.Paths {
		allFunctions = append(allFunctions, parseGlob(path)...)
	}

	for _, fn := range allFunctions {
		_, ok := p.Functions[fn.Name]
		if !ok {
			p.Functions[fn.Name] = fn
		} else {
			p.Functions[fn.Name].Locations = append(p.Functions[fn.Name].Locations, fn.Locations...)
		}
	}
	return nil
}
