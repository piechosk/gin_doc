package gindoc

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// Comments holds all extracted comment information from source files.
type Comments struct {
	// FuncComments maps function name -> doc comment text (plain, non-annotation lines)
	FuncComments map[string]string
	// FuncSummary maps function name -> @Summary value
	FuncSummary map[string]string
	// FuncDescription maps function name -> @Description value
	FuncDescription map[string]string
	// StructComments maps struct name -> doc comment text
	StructComments map[string]string
	// FieldComments maps struct name -> field name -> comment text
	FieldComments map[string]map[string]string
	// EmbeddedStructs maps struct name -> list of embedded (anonymous) struct type names
	EmbeddedStructs map[string][]string
	// StructTags maps struct name -> @Tag value (OpenAPI tag/group name)
	StructTags map[string]string
}

// ParseDir parses all .go files in the given directory (recursively) and extracts comments.
func ParseDir(dir string) (*Comments, error) {
	c := &Comments{
		FuncComments:    make(map[string]string),
		FuncSummary:     make(map[string]string),
		FuncDescription: make(map[string]string),
		StructComments:  make(map[string]string),
		FieldComments:   make(map[string]map[string]string),
		EmbeddedStructs: make(map[string][]string),
		StructTags:      make(map[string]string),
	}

	fset := token.NewFileSet()
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return nil
		}
		// 跳过隐藏目录和 vendor（根目录本身不跳过）
		base := filepath.Base(path)
		if path != dir && (strings.HasPrefix(base, ".") || base == "vendor") {
			return filepath.SkipDir
		}
		pkgs, err := parser.ParseDir(fset, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		for _, pkg := range pkgs {
			for _, file := range pkg.Files {
				c.extractFile(file)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return c, nil
}

// ParseFiles parses the given source files and extracts comments.
func ParseFiles(files ...string) (*Comments, error) {
	fset := token.NewFileSet()

	c := &Comments{
		FuncComments:    make(map[string]string),
		FuncSummary:     make(map[string]string),
		FuncDescription: make(map[string]string),
		StructComments:  make(map[string]string),
		FieldComments:   make(map[string]map[string]string),
		EmbeddedStructs: make(map[string][]string),
		StructTags:      make(map[string]string),
	}

	for _, path := range files {
		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		c.extractFile(f)
	}

	return c, nil
}

// FieldComment returns the comment for the given struct field, searching the struct itself
// and any embedded structs (recursively).
func (c *Comments) FieldComment(structName, fieldName string) string {
	return c.fieldCommentDeep(structName, fieldName, map[string]bool{})
}

func (c *Comments) fieldCommentDeep(structName, fieldName string, visited map[string]bool) string {
	if visited[structName] {
		return ""
	}
	visited[structName] = true

	// Check direct fields of this struct first
	if fieldMap, ok := c.FieldComments[structName]; ok {
		if desc, ok := fieldMap[fieldName]; ok && desc != "" {
			return desc
		}
	}
	// Recurse into embedded structs
	for _, embedded := range c.EmbeddedStructs[structName] {
		if desc := c.fieldCommentDeep(embedded, fieldName, visited); desc != "" {
			return desc
		}
	}
	return ""
}

func (c *Comments) extractFile(f *ast.File) {
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			c.extractFunc(d)
		case *ast.GenDecl:
			c.extractGenDecl(d)
		}
	}
}

func (c *Comments) extractFunc(fn *ast.FuncDecl) {
	if fn.Doc == nil {
		return
	}
	text := fn.Doc.Text()
	name := fn.Name.Name
	summary, desc, plain := parseAnnotations(text)
	if summary != "" {
		c.FuncSummary[name] = summary
	}
	if desc != "" {
		c.FuncDescription[name] = desc
	}
	if plain != "" {
		c.FuncComments[name] = plain
	}
}

func (c *Comments) extractGenDecl(decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}
		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			continue
		}

		structName := ts.Name.Name

		// struct-level doc: prefer spec doc, fall back to group doc
		docText := ""
		if ts.Doc != nil {
			docText = ts.Doc.Text()
			c.StructComments[structName] = cleanComment(docText)
		} else if decl.Doc != nil {
			docText = decl.Doc.Text()
			c.StructComments[structName] = cleanComment(docText)
		}
		// 解析 @Tag 注解
		if tag := parseAtTag(docText); tag != "" {
			c.StructTags[structName] = tag
		}

		fieldMap := make(map[string]string)
		var embeddedTypes []string

		for _, field := range st.Fields.List {
			if len(field.Names) == 0 {
				// Anonymous/embedded field
				typeName := embeddedTypeName(field.Type)
				if typeName != "" {
					embeddedTypes = append(embeddedTypes, typeName)
				}
				continue
			}
			comment := fieldComment(field)
			if comment == "" {
				continue
			}
			for _, name := range field.Names {
				fieldMap[name.Name] = comment
			}
		}

		if len(fieldMap) > 0 {
			c.FieldComments[structName] = fieldMap
		}
		if len(embeddedTypes) > 0 {
			c.EmbeddedStructs[structName] = embeddedTypes
		}
	}
}

// embeddedTypeName extracts the type name from an anonymous (embedded) field type expression.
func embeddedTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return embeddedTypeName(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	}
	return ""
}

// fieldComment returns the comment for a struct field.
// Priority: doc comment (above) > line comment (inline).
func fieldComment(field *ast.Field) string {
	if field.Doc != nil && field.Doc.Text() != "" {
		return cleanComment(field.Doc.Text())
	}
	if field.Comment != nil && field.Comment.Text() != "" {
		return cleanComment(field.Comment.Text())
	}
	return ""
}

// cleanComment trims whitespace and trailing newlines from a comment block.
func cleanComment(s string) string {
	return strings.TrimSpace(s)
}

// parseAtTag extracts the value of "@Tag <name>" from a doc comment string.
func parseAtTag(comment string) string {
	for _, line := range strings.Split(comment, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "@Tag ") {
			return strings.TrimSpace(line[len("@Tag "):])
		}
	}
	return ""
}

// parseAnnotations splits a doc comment into @Summary, @Description, and remaining plain text.
func parseAnnotations(comment string) (summary, description, plain string) {
	var plainLines []string
	for _, line := range strings.Split(comment, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "@Summary ") {
			summary = strings.TrimSpace(trimmed[len("@Summary "):])
		} else if strings.HasPrefix(trimmed, "@Description ") {
			description = strings.TrimSpace(trimmed[len("@Description "):])
		} else if trimmed != "" {
			plainLines = append(plainLines, trimmed)
		}
	}
	plain = strings.TrimSpace(strings.Join(plainLines, "\n"))
	return
}
