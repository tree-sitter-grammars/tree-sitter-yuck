package tree_sitter_yuck_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_yuck "github.com/tree-sitter-grammars/tree-sitter-yuck/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_yuck.Language())
	if language == nil {
		t.Errorf("Error loading Yuck grammar")
	}
}
