package lsp

import (
	"Nikium/lexer"
	"Nikium/parser"
	"Nikium/token"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
)

// JSON-RPC 2.0 Structures
type Request struct {
	Jsonrpc string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method"`
	Params  json.RawMessage  `json:"params,omitempty"`
}

type Response struct {
	Jsonrpc string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id"`
	Result  interface{}      `json:"result"`
	Error   *ResponseError   `json:"error,omitempty"`
}

type ResponseError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type Notification struct {
	Jsonrpc string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// LSP Structures
type InitializeResult struct {
	Capabilities ServerCapabilities `json:"capabilities"`
}

type ServerCapabilities struct {
	TextDocumentSync           int  `json:"textDocumentSync"`
	HoverProvider              bool `json:"hoverProvider"`
	DocumentFormattingProvider bool `json:"documentFormattingProvider"`
}

type TextDocumentItem struct {
	URI        string `json:"uri"`
	LanguageID string `json:"languageId"`
	Version    int    `json:"version"`
	Text       string `json:"text"`
}

type VersionedTextDocumentIdentifier struct {
	URI     string `json:"uri"`
	Version int    `json:"version"`
}

type TextDocumentIdentifier struct {
	URI string `json:"uri"`
}

type DidOpenTextDocumentParams struct {
	TextDocument TextDocumentItem `json:"textDocument"`
}

type DidChangeTextDocumentParams struct {
	TextDocument   VersionedTextDocumentIdentifier `json:"textDocument"`
	ContentChanges []TextDocumentContentChangeEvent `json:"contentChanges"`
}

type TextDocumentContentChangeEvent struct {
	Text string `json:"text"`
}

type PublishDiagnosticsParams struct {
	URI         string       `json:"uri"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"`
	Source   string `json:"source"`
	Message  string `json:"message"`
}

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

type HoverParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
}

type HoverResult struct {
	Contents MarkupContent `json:"contents"`
}

type MarkupContent struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

type DocumentFormattingParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Options      FormattingOptions      `json:"options"`
}

type FormattingOptions struct {
	TabSize      int  `json:"tabSize"`
	InsertSpaces bool `json:"insertSpaces"`
}

type TextEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

// Document Cache
type DocumentCache struct {
	mu    sync.RWMutex
	files map[string]string
}

func NewDocumentCache() *DocumentCache {
	return &DocumentCache{
		files: make(map[string]string),
	}
}

func (c *DocumentCache) Get(uri string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.files[uri]
	return val, ok
}

func (c *DocumentCache) Set(uri string, content string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.files[uri] = content
}

var (
	cache   = NewDocumentCache()
	writeMu sync.Mutex
)

// StartServer initializes the LSP server
func StartServer(in io.Reader, out io.Writer) {
	// Set up a simple logger to stderr so it doesn't pollute stdout
	log.SetOutput(os.Stderr)
	log.Println("Starting Nikium Language Server...")

	reader := bufio.NewReader(in)
	for {
		var contentLength int
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					return
				}
				log.Printf("Error reading header: %v", err)
				return
			}
			line = strings.TrimSpace(line)
			if line == "" {
				break
			}
			if strings.HasPrefix(line, "Content-Length:") {
				parts := strings.Split(line, ":")
				if len(parts) == 2 {
					val := strings.TrimSpace(parts[1])
					contentLength, _ = strconv.Atoi(val)
				}
			}
		}

		if contentLength == 0 {
			continue
		}

		body := make([]byte, contentLength)
		_, err := io.ReadFull(reader, body)
		if err != nil {
			log.Printf("Error reading body: %v", err)
			return
		}

		go handleMessage(body, out)
	}
}

func sendResponse(out io.Writer, resp interface{}) {
	writeMu.Lock()
	defer writeMu.Unlock()

	body, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Error marshaling response: %v", err)
		return
	}

	fmt.Fprintf(out, "Content-Length: %d\r\n\r\n%s", len(body), body)
}

func handleMessage(body []byte, out io.Writer) {
	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		log.Printf("Error unmarshaling request: %v", err)
		return
	}

	switch req.Method {
	case "initialize":
		res := Response{
			Jsonrpc: "2.0",
			ID:      req.ID,
			Result: InitializeResult{
				Capabilities: ServerCapabilities{
					TextDocumentSync:           1, // Full document synchronization
					HoverProvider:              true,
					DocumentFormattingProvider: true,
				},
			},
		}
		sendResponse(out, res)

	case "initialized":
		// Handshake complete, nothing to respond

	case "textDocument/didOpen":
		var params DidOpenTextDocumentParams
		if err := json.Unmarshal(req.Params, &params); err == nil {
			cache.Set(params.TextDocument.URI, params.TextDocument.Text)
			publishDiagnostics(params.TextDocument.URI, params.TextDocument.Text, out)
		}

	case "textDocument/didChange":
		var params DidChangeTextDocumentParams
		if err := json.Unmarshal(req.Params, &params); err == nil && len(params.ContentChanges) > 0 {
			cache.Set(params.TextDocument.URI, params.ContentChanges[0].Text)
			publishDiagnostics(params.TextDocument.URI, params.ContentChanges[0].Text, out)
		}

	case "textDocument/didSave":
		// We already handle it on didChange, but we can republish just in case
		var params DidChangeTextDocumentParams
		if err := json.Unmarshal(req.Params, &params); err == nil {
			if content, ok := cache.Get(params.TextDocument.URI); ok {
				publishDiagnostics(params.TextDocument.URI, content, out)
			}
		}

	case "textDocument/hover":
		var params HoverParams
		if err := json.Unmarshal(req.Params, &params); err == nil {
			var result interface{} = nil
			if content, ok := cache.Get(params.TextDocument.URI); ok {
				tok, found := findTokenAt(content, params.Position.Line, params.Position.Character)
				if found {
					if doc, exists := hoverDocs[tok.Literal]; exists {
						result = HoverResult{
							Contents: MarkupContent{
								Kind:  "markdown",
								Value: doc,
							},
						}
					} else if tok.Type == token.IDENT {
						// Generic documentation for identifier
						result = HoverResult{
							Contents: MarkupContent{
								Kind:  "markdown",
								Value: fmt.Sprintf("**%s**\n\nVariable or function identifier.", tok.Literal),
							},
						}
					}
				}
			}
			res := Response{
				Jsonrpc: "2.0",
				ID:      req.ID,
				Result:  result,
			}
			sendResponse(out, res)
		}

	case "textDocument/formatting":
		var params DocumentFormattingParams
		if err := json.Unmarshal(req.Params, &params); err == nil {
			var result interface{} = []TextEdit{}
			if content, ok := cache.Get(params.TextDocument.URI); ok {
				formatted := FormatNikium(content, params.Options)
				lines := strings.Split(content, "\n")
				result = []TextEdit{
					{
						Range: Range{
							Start: Position{Line: 0, Character: 0},
							End:   Position{Line: len(lines), Character: 0},
						},
						NewText: formatted,
					},
				}
			}
			res := Response{
				Jsonrpc: "2.0",
				ID:      req.ID,
				Result:  result,
			}
			sendResponse(out, res)
		}
	}
}

func publishDiagnostics(uri string, text string, out io.Writer) {
	l := lexer.New(text)
	p := parser.New(l)
	p.ParseProgram()

	var diagnostics []Diagnostic

	for _, err := range p.ErrorsDetailed() {
		// Convert 1-indexed Line/Column to 0-indexed LSP line/character
		line := err.Line - 1
		col := err.Column - 1
		if line < 0 {
			line = 0
		}
		if col < 0 {
			col = 0
		}

		diagnostics = append(diagnostics, Diagnostic{
			Range: Range{
				Start: Position{Line: line, Character: col},
				End:   Position{Line: line, Character: col + 1},
			},
			Severity: 1, // Error
			Source:   "Nikium Parser",
			Message:  err.Message,
		})
	}

	notify := Notification{
		Jsonrpc: "2.0",
		Method:  "textDocument/publishDiagnostics",
		Params: PublishDiagnosticsParams{
			URI:         uri,
			Diagnostics: diagnostics,
		},
	}
	sendResponse(out, notify)
}

func findTokenAt(content string, line int, char int) (token.Token, bool) {
	l := lexer.New(content)
	for {
		tok := l.NextToken()
		if tok.Type == token.EOF {
			break
		}
		// Convert to 1-indexed target matching lexer coordinates
		targetLine := line + 1
		targetCol := char + 1

		if tok.Line == targetLine {
			startCol := tok.Column
			endCol := tok.Column + len(tok.Literal)
			if targetCol >= startCol && targetCol < endCol {
				return tok, true
			}
		}
	}
	return token.Token{}, false
}

// FormatNikium handles indentation and spacing formatting
func FormatNikium(code string, options FormattingOptions) string {
	var indentStr string
	if options.InsertSpaces {
		indentStr = strings.Repeat(" ", options.TabSize)
	} else {
		indentStr = "\t"
	}

	lines := strings.Split(code, "\n")
	var formattedLines []string
	indentLevel := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			formattedLines = append(formattedLines, "")
			continue
		}

		// Strip comments for bracket/indent checks, but keep the original trimmed line for final output
		checkLine := stripComment(trimmed)

		// Adjust indentation before printing if it starts with a closing symbol
		startsWithClosing := strings.HasPrefix(checkLine, "}") || strings.HasPrefix(checkLine, ")") || strings.HasPrefix(checkLine, "]")
		if startsWithClosing && indentLevel > 0 {
			indentLevel--
		}

		indent := strings.Repeat(indentStr, indentLevel)
		formattedLines = append(formattedLines, indent+trimmed)

		// Adjust indentation for subsequent lines if it ends with an opening symbol
		endsWithOpening := strings.HasSuffix(checkLine, "{") || strings.HasSuffix(checkLine, "(") || strings.HasSuffix(checkLine, "[")
		if endsWithOpening {
			indentLevel++
		}
	}

	return strings.Join(formattedLines, "\n")
}

func stripComment(line string) string {
	inString := false
	for i := 0; i < len(line)-1; i++ {
		if line[i] == '"' && (i == 0 || line[i-1] != '\\') {
			inString = !inString
		}
		if !inString && line[i] == '/' && line[i+1] == '/' {
			return strings.TrimSpace(line[:i])
		}
	}
	return line
}

var hoverDocs = map[string]string{
	"len":   "**len(x)**\n\nReturns the length of a string or array.",
	"push":  "**push(arr, val)**\n\nAppends `val` to `arr` and returns the new array.",
	"abs":   "**abs(a)**\n\nReturns the absolute value of `a`.",
	"min":   "**min(a, b)**\n\nReturns the smaller of two values.",
	"max":   "**max(a, b)**\n\nReturns the larger of two values.",
	"pow":   "**pow(base, exp)**\n\nReturns the integer exponentiation of `base` to `exp`.",
	"clamp": "**clamp(val, lo, hi)**\n\nClamps `val` to the range `[lo, hi]`.",
	"new":   "**new**\n\nInstantiates a new instance of a struct on the heap.\n\nExample:\n```nikium\nptr = new Point(30, 40);\n```",
	"struct": "**struct**\n\nDeclares a structure type definition.\n\nExample:\n```nikium\nstruct Point {\n    x: i64;\n    y: i64;\n}\n```",
	"fn":    "**fn**\n\nDeclares a function literal or generic function.\n\nExample:\n```nikium\nfn add(a, b) {\n    return a + b;\n}\n```",
	"let":   "**let**\n\nDeclares a variable binding.\n\nExample:\n```nikium\nlet x = 10;\n```",
	"true":  "**true**\n\nBoolean literal representing the true value.",
	"false": "**false**\n\nBoolean literal representing the false value.",
	"if":    "**if**\n\nConditional branching expression.\n\nExample:\n```nikium\nif (x > 5) {\n    print \"Greater\";\n}\n```",
	"else":  "**else**\n\nFallback branch for an `if` expression.",
	"while": "**while**\n\nLooping structure evaluated while condition is true.\n\nExample:\n```nikium\nwhile (x > 0) {\n    x = x - 1;\n}\n```",
	"for":   "**for**\n\nIterative loop structure with initialization, condition, and post-step.\n\nExample:\n```nikium\nfor (i = 0; i < 10; i++) {\n    print i;\n}\n```",
}
