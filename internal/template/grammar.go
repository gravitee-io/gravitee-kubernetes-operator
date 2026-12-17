// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package template

import (
	"errors"
	"fmt"
	"text/template"
	"text/template/parse"
)

const supportedForms = `only [[ secret "name/key" ]] and [[ configmap "name/key" ]] are`

// referenceCallArgs counts the function name and its single argument.
const referenceCallArgs = 2

// ErrUnsupportedForm is behind every refusal of checkGrammar, so that drift can tell a template
// written before these forms were the only ones accepted from a failure to resolve it.
var ErrUnsupportedForm = errors.New("unsupported template form")

type unsupportedFormError struct {
	message string
}

func (e unsupportedFormError) Error() string { return e.message }

func (e unsupportedFormError) Unwrap() error { return ErrUnsupportedForm }

func unsupported(format string, args ...any) error {
	return unsupportedFormError{fmt.Sprintf(format, args...) + ", " + supportedForms}
}

// checkGrammar accepts text and actions calling secret or configmap with one string argument.
// Anything else of the template language is refused before execution.
func checkGrammar(t *template.Template) error {
	if len(t.Templates()) > 1 {
		return unsupported("template definitions are not supported")
	}
	if t.Tree == nil || t.Root == nil {
		return nil
	}
	return checkNode(t.Root)
}

func checkNode(node parse.Node) error {
	switch n := node.(type) {
	case *parse.ListNode:
		for _, child := range n.Nodes {
			if err := checkNode(child); err != nil {
				return err
			}
		}
		return nil
	case *parse.TextNode, *parse.CommentNode:
		return nil
	case *parse.ActionNode:
		if isReferenceCall(n.Pipe) || isStringLiteral(n.Pipe) {
			return nil
		}
		return unsupported("template [[ %s ]] is not supported", n.Pipe)
	default:
		return unsupported("template %s is not supported", describe(node))
	}
}

func isReferenceCall(pipe *parse.PipeNode) bool {
	if pipe == nil || len(pipe.Decl) > 0 || len(pipe.Cmds) != 1 {
		return false
	}
	args := pipe.Cmds[0].Args
	if len(args) != referenceCallArgs {
		return false
	}
	fn, ok := args[0].(*parse.IdentifierNode)
	if !ok || (fn.Ident != "secret" && fn.Ident != "configmap") {
		return false
	}
	_, ok = args[1].(*parse.StringNode)
	return ok
}

// isStringLiteral accepts a quoted string, such as [[ "[[" ]], which keeps the delimiters as text.
func isStringLiteral(pipe *parse.PipeNode) bool {
	if pipe == nil || len(pipe.Decl) > 0 || len(pipe.Cmds) != 1 || len(pipe.Cmds[0].Args) != 1 {
		return false
	}
	_, ok := pipe.Cmds[0].Args[0].(*parse.StringNode)
	return ok
}

func describe(node parse.Node) string {
	switch node.(type) {
	case *parse.IfNode:
		return "if"
	case *parse.RangeNode:
		return "range"
	case *parse.WithNode:
		return "with"
	case *parse.TemplateNode:
		return "template"
	case *parse.BreakNode:
		return "break"
	case *parse.ContinueNode:
		return "continue"
	default:
		return fmt.Sprintf("node %T", node)
	}
}
