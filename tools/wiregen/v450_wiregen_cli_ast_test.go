package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"birthseed/internal/sim/wire"
)

func TestV450WiregenCLIRunSuccessAndErrorPaths(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..")
	tmp := t.TempDir()
	outTS := filepath.Join(tmp, "ts", "wire.d.ts")
	outSchema := filepath.Join(tmp, "go", "command_schema_gen.go")
	outErrTS := filepath.Join(tmp, "ts", "errors.ts")
	outElecTS := filepath.Join(tmp, "electron", "errors_gen.ts")

	var stderr bytes.Buffer
	err := run([]string{
		"-out", outTS,
		"-cmd-schema-out", outSchema,
		"-errors-out", outErrTS,
		"-electron-errors-out", outElecTS,
		"-sim-dir", filepath.Join(root, "internal", "sim"),
		"-wire-dir", filepath.Join(root, "internal", "sim", "wire"),
		"-server-dir", filepath.Join(root, "internal", "server"),
	}, &stderr)
	if err != nil {
		t.Fatalf("run() full generation failed: %v (stderr=%s)", err, stderr.String())
	}

	for _, p := range []string{outTS, outSchema, outErrTS, outElecTS} {
		raw, rErr := os.ReadFile(p)
		if rErr != nil || len(raw) == 0 {
			t.Fatalf("expected non-empty generated artifact %s: err=%v len=%d", p, rErr, len(raw))
		}
	}

	// Single errors-out target (leaves electron-errors-out empty -> hits empty-target skip).
	outErrOnly := filepath.Join(tmp, "single", "errors.ts")
	if err := run([]string{
		"-out", filepath.Join(tmp, "single", "wire.d.ts"),
		"-errors-out", outErrOnly,
		"-sim-dir", filepath.Join(root, "internal", "sim"),
		"-wire-dir", filepath.Join(root, "internal", "sim", "wire"),
		"-server-dir", filepath.Join(root, "internal", "server"),
	}, &stderr); err != nil {
		t.Fatalf("run() single errors-out failed: %v", err)
	}

	// Error paths: bad flag, unwritable out, missing sim-dir, missing wire-dir, unwritable schema/errors paths.
	fileBlocker := filepath.Join(tmp, "blocker")
	if err := os.WriteFile(fileBlocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("write blocker: %v", err)
	}
	dirAsFile := filepath.Join(tmp, "existing-dir")
	if err := os.MkdirAll(dirAsFile, 0o750); err != nil {
		t.Fatalf("mkdir existing-dir: %v", err)
	}

	errorCases := []struct {
		name string
		args []string
	}{
		{"bad flag", []string{"-nonexistent-flag"}},
		{"mkdir out fails", []string{"-out", filepath.Join(fileBlocker, "sub", "wire.d.ts")}},
		{"write out fails on dir", []string{"-out", dirAsFile}},
		{"missing sim dir", []string{"-out", outTS, "-cmd-schema-out", outSchema, "-sim-dir", filepath.Join(tmp, "missing-sim")}},
		{"mkdir schema fails", []string{"-out", outTS, "-cmd-schema-out", filepath.Join(fileBlocker, "sub", "schema.go"), "-sim-dir", filepath.Join(root, "internal", "sim")}},
		{"write schema fails on dir", []string{"-out", outTS, "-cmd-schema-out", dirAsFile, "-sim-dir", filepath.Join(root, "internal", "sim")}},
		{"missing wire dir", []string{"-out", outTS, "-errors-out", outErrTS, "-wire-dir", filepath.Join(tmp, "missing-wire")}},
		{"mkdir errors fails", []string{
			"-out", outTS,
			"-errors-out", filepath.Join(fileBlocker, "sub", "errors.ts"),
			"-sim-dir", filepath.Join(root, "internal", "sim"),
			"-wire-dir", filepath.Join(root, "internal", "sim", "wire"),
			"-server-dir", filepath.Join(root, "internal", "server"),
		}},
		{"write errors fails on dir", []string{
			"-out", outTS,
			"-errors-out", dirAsFile,
			"-sim-dir", filepath.Join(root, "internal", "sim"),
			"-wire-dir", filepath.Join(root, "internal", "sim", "wire"),
			"-server-dir", filepath.Join(root, "internal", "server"),
		}},
	}
	for _, tc := range errorCases {
		stderr.Reset()
		if err := run(tc.args, &stderr); err == nil {
			t.Errorf("case %q: expected error, got nil", tc.name)
		}
	}
}

func TestV450WiregenASTTypeAndEnumEdgeCases(t *testing.T) {
	t.Parallel()

	// Exercise goTypeToTS branches not hit by current wire DTO roots (ContractIDStr, []byte, chan).
	if got := goTypeToTS(reflect.TypeOf(wire.ContractIDStr(""))); got != "ContractIDStr" {
		t.Fatalf("goTypeToTS(ContractIDStr) = %q, want ContractIDStr", got)
	}
	if got := goTypeToTS(reflect.TypeOf([]byte(nil))); got != "string" {
		t.Fatalf("goTypeToTS([]byte) = %q, want string", got)
	}
	if got := goTypeToTS(reflect.TypeOf((chan int)(nil))); got != "unknown" {
		t.Fatalf("goTypeToTS(chan int) = %q, want unknown", got)
	}

	// Exercise exprTypeName default branch + astExprToWireFieldType pointer branch.
	if got := exprTypeName(&ast.BasicLit{Kind: token.INT, Value: "1"}); got != "" {
		t.Fatalf("exprTypeName(BasicLit) = %q, want empty", got)
	}
	if got := astExprToWireFieldType(&ast.StarExpr{X: ast.NewIdent("bool")}, "flag"); got != "bool" {
		t.Fatalf("astExprToWireFieldType(*bool) = %q, want bool", got)
	}
	if got := astExprToWireFieldType(&ast.MapType{Key: ast.NewIdent("string"), Value: ast.NewIdent("int")}, "meta"); got != "string" {
		t.Fatalf("astExprToWireFieldType(map) = %q, want string", got)
	}

	// Exercise extractFieldEnums explicit enum tag and edge cases.
	gotTag := extractFieldEnums(`json:"mode" enum:"alpha, beta, alpha, "`, nil)
	if len(gotTag) != 2 || gotTag[0] != "alpha" || gotTag[1] != "beta" {
		t.Fatalf("extractFieldEnums(tag) = %v, want [alpha beta]", gotTag)
	}
	if isEnumToken("") || isEnumToken(strings.Repeat("a", 49)) || isEnumToken("bad token!") {
		t.Fatal("isEnumToken accepted invalid token")
	}

	// Exercise evalSignedIntLit across +, -, string lit, and invalid AST expressions.
	if v, ok := evalSignedIntLit(&ast.BasicLit{Kind: token.STRING, Value: `"x"`}); ok || v != 0 {
		t.Fatalf("evalSignedIntLit(string) = (%d, %v), want (0, false)", v, ok)
	}
	if v, ok := evalSignedIntLit(&ast.UnaryExpr{Op: token.ADD, X: &ast.BasicLit{Kind: token.INT, Value: "42"}}); !ok || v != 42 {
		t.Fatalf("evalSignedIntLit(+42) = (%d, %v), want (42, true)", v, ok)
	}
	if v, ok := evalSignedIntLit(&ast.UnaryExpr{Op: token.SUB, X: &ast.BasicLit{Kind: token.STRING, Value: `"x"`}}); ok || v != 0 {
		t.Fatalf("evalSignedIntLit(-str) = (%d, %v), want (0, false)", v, ok)
	}
	if v, ok := evalSignedIntLit(ast.NewIdent("notALit")); ok || v != 0 {
		t.Fatalf("evalSignedIntLit(ident) = (%d, %v), want (0, false)", v, ok)
	}
}

func TestV450WiregenSyntheticASTExtractionAndErrors(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	simDir := filepath.Join(tmp, "internal", "sim")
	modDir := filepath.Join(tmp, "internal", "domain", "modern")
	wireDir := filepath.Join(tmp, "internal", "sim", "wire")
	srvDir := filepath.Join(tmp, "internal", "server")
	for _, d := range []string{simDir, modDir, wireDir, srvDir} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}

	// Synthetic modern package with valid + invalid Go files to test parseModernStructSchemas resilience.
	if err := os.WriteFile(filepath.Join(modDir, "broken.go"), []byte("package modern\nfunc broken("), 0o600); err != nil {
		t.Fatalf("write broken modern: %v", err)
	}
	if err := os.WriteFile(filepath.Join(modDir, "types.go"), []byte(`package modern
type NestedCfg struct {
	Enabled bool `+"`json:\"enabled\"`"+`
}
`), 0o600); err != nil {
		t.Fatalf("write modern types: %v", err)
	}

	// Synthetic sim package exercising string-literal RegisterCommand, direct Cmd* fallback, bad json tags, mixed non-int enum on int field, etc.
	simSrc := `package sim

const (
	CmdAlpha = "alpha_cmd"
	CmdDirect = "direct_cmd"
)

type AlphaPayload struct {
	unexported int
	NoTag      string ` + "`other:\"x\"`" + `
	EmptyName  string ` + "`json:\",omitempty\"`" + `
	Mode       string ` + "`json:\"mode\" enum:\"fast,slow\"`" + `
	Count      int    ` + "`json:\"count,omitempty\"`" + ` // 1 | two
	Nested     modern.NestedCfg ` + "`json:\"nested\"`" + `
}

type DirectPayload struct {
	Target string ` + "`json:\"target\"`" + `
}

type alphaHandler struct{}

func (h *alphaHandler) Plan() {
	_ = UnmarshalPayload[AlphaPayload](nil)
}

func registerAll(e any) {
	e.RegisterCommand("raw_alpha", &alphaHandler{})
	e.RegisterCommand(CmdAlpha, &alphaHandler{})
}
`
	if err := os.WriteFile(filepath.Join(simDir, "commands.go"), []byte(simSrc), 0o600); err != nil {
		t.Fatalf("write synthetic commands.go: %v", err)
	}

	gotSchema, err := generateCommandSchemas(simDir)
	if err != nil {
		t.Fatalf("generateCommandSchemas(synthetic): %v", err)
	}
	for _, want := range []string{
		`"alpha_cmd":`,
		`"raw_alpha":`,
		`"direct_cmd":`,
		`Name: "mode", Type: "string", Required: true, Enum: []string{"fast", "slow"}`,
		`Name: "count", Type: "int", Enum: []string{"1", "two"}`,
		`Name: "nested", Type: "object", Required: true, Properties:`,
	} {
		if !strings.Contains(gotSchema, want) {
			t.Fatalf("generated synthetic schema missing %q:\n%s", want, gotSchema)
		}
	}

	// Missing modern dir returns empty map without panic.
	if m := parseModernStructSchemas(filepath.Join(tmp, "no-modern")); len(m) != 0 {
		t.Fatalf("expected empty modern struct map for missing dir, got %v", m)
	}

	// Syntax error in simDir must fail generateCommandSchemas.
	if err := os.WriteFile(filepath.Join(simDir, "syntax_err.go"), []byte("package sim\ntype X struct {"), 0o600); err != nil {
		t.Fatalf("write syntax_err.go: %v", err)
	}
	if _, err := generateCommandSchemas(simDir); err == nil {
		t.Fatal("expected syntax error from generateCommandSchemas")
	}

	// Exercise error-catalog extractors with synthetic protocol/error_codes/server files and error paths.
	protoPath := filepath.Join(wireDir, "protocol.go")
	if err := os.WriteFile(protoPath, []byte(`package wire
type Dummy struct{}
const (
	NotACode = -32001
	CodeTooHigh = -100
	CodeCustomErr = -32099
)
`), 0o600); err != nil {
		t.Fatalf("write protocol.go: %v", err)
	}
	errCodesPath := filepath.Join(simDir, "error_codes.go")
	if err := os.WriteFile(errCodesPath, []byte(`package sim
type Dummy struct{}
const (
	OtherConst = "ignored"
	ErrCodeNotLit = 123
	ErrCodeEmpty = ""
	ErrCodeDemo = "modern.err.demo"
)
`), 0o600); err != nil {
		t.Fatalf("write error_codes.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(srvDir, "srv.go"), []byte(`package server
var key = "modern.err.server.synthetic"
`), 0o600); err != nil {
		t.Fatalf("write srv.go: %v", err)
	}

	cat, err := generateTSErrorCatalog(wireDir, simDir, srvDir)
	if err != nil {
		t.Fatalf("generateTSErrorCatalog(synthetic): %v", err)
	}
	if !strings.Contains(cat, "CodeCustomErr: -32099") || !strings.Contains(cat, "'modern.err.demo'") || !strings.Contains(cat, "'modern.err.server.synthetic'") {
		t.Fatalf("synthetic error catalog missing expected entries:\n%s", cat)
	}

	// Error cases for generateTSErrorCatalog / extractRPCCodes / extractSimErrCodeConsts / extractServerErrorKeys.
	if _, err := generateTSErrorCatalog(filepath.Join(tmp, "missing"), simDir, srvDir); err == nil {
		t.Fatal("expected error for missing protocol.go")
	}
	if _, err := generateTSErrorCatalog(wireDir, filepath.Join(tmp, "missing"), srvDir); err == nil {
		t.Fatal("expected error for missing error_codes.go")
	}
	if _, err := generateTSErrorCatalog(wireDir, simDir, filepath.Join(tmp, "missing")); err == nil {
		t.Fatal("expected error for missing serverDir")
	}
	if err := os.WriteFile(filepath.Join(srvDir, "bad.go"), []byte("package server\nfunc x("), 0o600); err != nil {
		t.Fatalf("write bad.go: %v", err)
	}
	if _, err := extractServerErrorKeys(srvDir); err == nil {
		t.Fatal("expected parse error from extractServerErrorKeys")
	}

	// Ensure extractStructFields skips invalid backtick/unquoted tag syntax gracefully via manual AST.
	fset := token.NewFileSet()
	f, pErr := parser.ParseFile(fset, "badtag.go", `package x
type S struct {
	A string
}
`, 0)
	if pErr != nil {
		t.Fatalf("parse badtag: %v", pErr)
	}
	st := f.Decls[0].(*ast.GenDecl).Specs[0].(*ast.TypeSpec).Type.(*ast.StructType)
	st.Fields.List[0].Tag = &ast.BasicLit{Kind: token.STRING, Value: "unterminated"}
	if got := extractStructFields(st, nil); len(got) != 0 {
		t.Fatalf("expected 0 fields for invalid tag literal, got %+v", got)
	}
}
