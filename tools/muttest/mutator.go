package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"reflect"
	"slices"
)

// OperatorKind identifies the AST mutation operator class.
type OperatorKind string

const (
	OpRelational OperatorKind = "relational"
	OpEquality   OperatorKind = "equality"
	OpLogical    OperatorKind = "logical"
	OpArithmetic OperatorKind = "arithmetic"
	OpNegation   OperatorKind = "negation"
)

// LineRange represents an inclusive 1-based line interval [Start, End].
type LineRange struct {
	Start int
	End   int
}

// Contains reports whether line falls inside r.
func (r LineRange) Contains(line int) bool {
	return line >= r.Start && line <= r.End
}

// MutationSite describes a single deterministic AST mutation candidate in a Go source file.
type MutationSite struct {
	File        string       `json:"file"`
	Package     string       `json:"package"`
	Line        int          `json:"line"`
	Column      int          `json:"column"`
	NodeIndex   int          `json:"node_index"`
	Operator    OperatorKind `json:"operator"`
	Original    string       `json:"original"`
	Mutated     string       `json:"mutated"`
	Description string       `json:"description"`
	mutatedTok  token.Token
	isUnaryNot  bool
}

var binaryMutations = map[token.Token]struct {
	op   OperatorKind
	next token.Token
}{
	token.LSS:  {op: OpRelational, next: token.LEQ},
	token.LEQ:  {op: OpRelational, next: token.LSS},
	token.GTR:  {op: OpRelational, next: token.GEQ},
	token.GEQ:  {op: OpRelational, next: token.GTR},
	token.EQL:  {op: OpEquality, next: token.NEQ},
	token.NEQ:  {op: OpEquality, next: token.EQL},
	token.LAND: {op: OpLogical, next: token.LOR},
	token.LOR:  {op: OpLogical, next: token.LAND},
	token.ADD:  {op: OpArithmetic, next: token.SUB},
	token.SUB:  {op: OpArithmetic, next: token.ADD},
	token.MUL:  {op: OpArithmetic, next: token.QUO},
	token.QUO:  {op: OpArithmetic, next: token.MUL},
}

func isStringLit(expr ast.Expr) bool {
	lit, ok := expr.(*ast.BasicLit)
	return ok && lit.Kind == token.STRING
}

func lineInRanges(line int, ranges []LineRange) bool {
	if len(ranges) == 0 {
		return true
	}
	for _, r := range ranges {
		if r.Contains(line) {
			return true
		}
	}
	return false
}

// DiscoverMutations parses a Go file and collects all supported AST mutation sites.
// If allowedLines is non-empty, only sites on those line numbers are returned.
func DiscoverMutations(filePath, pkgPath string, src []byte, allowedLines []LineRange) ([]MutationSite, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filePath, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", filePath, err)
	}

	var sites []MutationSite
	nodeIdx := 0
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		// Skip const declarations because mutating compile-time constants almost always causes compile errors or breaks iota.
		if gd, ok := n.(*ast.GenDecl); ok && gd.Tok == token.CONST {
			return false
		}
		switch node := n.(type) {
		case *ast.BinaryExpr:
			spec, ok := binaryMutations[node.Op]
			if !ok {
				return true
			}
			// Skip obvious string literal concatenation (`"a" + b`) which never compiles with `-`.
			if node.Op == token.ADD && (isStringLit(node.X) || isStringLit(node.Y)) {
				return true
			}
			curIdx := nodeIdx
			nodeIdx++
			pos := fset.Position(node.OpPos)
			if !lineInRanges(pos.Line, allowedLines) {
				return true
			}
			sites = append(sites, MutationSite{
				File:        filePath,
				Package:     pkgPath,
				Line:        pos.Line,
				Column:      pos.Column,
				NodeIndex:   curIdx,
				Operator:    spec.op,
				Original:    node.Op.String(),
				Mutated:     spec.next.String(),
				Description: fmt.Sprintf("%s -> %s", node.Op.String(), spec.next.String()),
				mutatedTok:  spec.next,
			})
		case *ast.UnaryExpr:
			if node.Op != token.NOT {
				return true
			}
			curIdx := nodeIdx
			nodeIdx++
			pos := fset.Position(node.OpPos)
			if !lineInRanges(pos.Line, allowedLines) {
				return true
			}
			sites = append(sites, MutationSite{
				File:        filePath,
				Package:     pkgPath,
				Line:        pos.Line,
				Column:      pos.Column,
				NodeIndex:   curIdx,
				Operator:    OpNegation,
				Original:    "!",
				Mutated:     "(removed !)",
				Description: "remove unary negation (!)",
				isUnaryNot:  true,
			})
		}
		return true
	})

	return sites, nil
}

// SampleSites deterministically selects up to maxPerFile sites evenly across the file
// when maxPerFile > 0 and len(sites) > maxPerFile.
func SampleSites(sites []MutationSite, maxPerFile int) []MutationSite {
	if maxPerFile <= 0 || len(sites) <= maxPerFile {
		return slices.Clone(sites)
	}
	out := make([]MutationSite, 0, maxPerFile)
	total := len(sites)
	for i := 0; i < maxPerFile; i++ {
		idx := (i * total) / maxPerFile
		out = append(out, sites[idx])
	}
	return out
}

// ApplyMutation parses src, applies the single mutation described by site, and prints valid Go source.
func ApplyMutation(filePath string, src []byte, site MutationSite) ([]byte, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filePath, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", filePath, err)
	}

	var (
		targetUnary *ast.UnaryExpr
		applied     bool
		nodeIdx     int
	)
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil || applied {
			return false
		}
		if gd, ok := n.(*ast.GenDecl); ok && gd.Tok == token.CONST {
			return false
		}
		switch node := n.(type) {
		case *ast.BinaryExpr:
			if _, ok := binaryMutations[node.Op]; !ok {
				return true
			}
			if node.Op == token.ADD && (isStringLit(node.X) || isStringLit(node.Y)) {
				return true
			}
			curIdx := nodeIdx
			nodeIdx++
			if curIdx == site.NodeIndex && !site.isUnaryNot {
				node.Op = site.mutatedTok
				applied = true
				return false
			}
		case *ast.UnaryExpr:
			if node.Op != token.NOT {
				return true
			}
			curIdx := nodeIdx
			nodeIdx++
			if curIdx == site.NodeIndex && site.isUnaryNot {
				targetUnary = node
				applied = true
				return false
			}
		}
		return true
	})

	if !applied {
		return nil, fmt.Errorf("mutation site index %d not found in %s", site.NodeIndex, filePath)
	}
	if targetUnary != nil {
		replacement := &ast.ParenExpr{X: targetUnary.X}
		if !replaceExprInAST(reflect.ValueOf(file), targetUnary, replacement, make(map[uintptr]bool)) {
			return nil, fmt.Errorf("failed to rewrite unary negation node %d in %s", site.NodeIndex, filePath)
		}
	}

	var buf bytes.Buffer
	cfg := printer.Config{Mode: printer.TabIndent | printer.UseSpaces, Tabwidth: 8}
	if err := cfg.Fprint(&buf, fset, file); err != nil {
		return nil, fmt.Errorf("print mutated %s: %w", filePath, err)
	}
	return buf.Bytes(), nil
}

// replaceExprInAST replaces pointer target with replacement anywhere inside an ast.Node tree.
func replaceExprInAST(v reflect.Value, target *ast.UnaryExpr, replacement ast.Expr, visited map[uintptr]bool) bool {
	if !v.IsValid() {
		return false
	}
	switch v.Kind() {
	case reflect.Interface:
		if v.IsNil() {
			return false
		}
		if v.Elem().Kind() == reflect.Pointer && v.Elem().Interface() == target {
			if v.CanSet() {
				v.Set(reflect.ValueOf(replacement))
				return true
			}
			return false
		}
		return replaceExprInAST(v.Elem(), target, replacement, visited)
	case reflect.Pointer:
		if v.IsNil() {
			return false
		}
		if v.CanInterface() {
			switch v.Interface().(type) {
			case *ast.CommentGroup, *ast.Comment:
				return false
			}
		}
		ptr := v.Pointer()
		if visited[ptr] {
			return false
		}
		visited[ptr] = true
		return replaceExprInAST(v.Elem(), target, replacement, visited)
	case reflect.Struct:
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			name := t.Field(i).Name
			if name == "Obj" || name == "Scope" {
				continue
			}
			f := v.Field(i)
			if !f.CanInterface() {
				continue
			}
			if replaceExprInAST(f, target, replacement, visited) {
				return true
			}
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			if replaceExprInAST(v.Index(i), target, replacement, visited) {
				return true
			}
		}
	default:
		return false
	}
	return false
}

// ReadSourceFile loads a Go source file from disk.
func ReadSourceFile(path string) ([]byte, error) {
	raw, err := os.ReadFile(path) // #nosec G304 -- local repo file path resolved by CLI
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return raw, nil
}
